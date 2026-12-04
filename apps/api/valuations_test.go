package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"hypnoshroom.local/research/datasets"
	"hypnoshroom.local/research/internal/providers"
	"hypnoshroom.local/research/internal/securities"
	"hypnoshroom.local/research/internal/statements"
	"hypnoshroom.local/research/internal/store"
	"hypnoshroom.local/research/internal/valuation"
	"hypnoshroom.local/research/migrations"
)

func valuationTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL required for saved valuation lifecycle")
	}
	ctx := context.Background()
	admin, e := pgxpool.New(ctx, dsn)
	if e != nil {
		t.Fatal(e)
	}
	schema := fmt.Sprintf("valuation_test_%d", time.Now().UnixNano())
	if _, e = admin.Exec(ctx, "CREATE SCHEMA "+schema); e != nil {
		admin.Close()
		t.Fatal(e)
	}
	t.Cleanup(func() {
		defer admin.Close()
		if _, e := admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); e != nil {
			t.Error(e)
		}
	})
	cfg, e := pgxpool.ParseConfig(dsn)
	if e != nil {
		t.Fatal(e)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	db, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(db.Close)
	return db
}

func apiCall(t *testing.T, h http.Handler, method, path string, body any, status int, dst any) {
	t.Helper()
	data, e := json.Marshal(body)
	if e != nil {
		t.Fatal(e)
	}
	r := httptest.NewRequest(method, path, bytes.NewReader(data))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != status {
		t.Fatalf("%s %s: expected %d, got %d: %s", method, path, status, w.Code, w.Body.String())
	}
	if dst != nil {
		if e := json.Unmarshal(w.Body.Bytes(), dst); e != nil {
			t.Fatal(e)
		}
	}
}

func TestSavedValuationLifecycle(t *testing.T) {
	db := valuationTestPool(t)
	ctx := context.Background()
	if e := migrations.Apply(ctx, db); e != nil {
		t.Fatal(e)
	}
	b, e := (providers.EDGAR{Reader: datasets.Reader{}, Source: "fixture"}).Load(ctx, securities.FixtureCIK, func(context.Context, providers.Document) error { return nil })
	if e != nil {
		t.Fatal(e)
	}
	_, e = db.Exec(ctx, "INSERT INTO company(cik,name,sic,industry,tickers,exchanges,source) VALUES($1,$2,$3,$4,$5,$6,$7)", b.Company.CIK, b.Company.Name, b.Company.SIC, b.Company.Industry, b.Company.Tickers, b.Company.Exchanges, b.Company.Source)
	if e != nil {
		t.Fatal(e)
	}
	revised := false
	a := api{db: db, snapshot: func(_ context.Context, _ string, cutoff time.Time) (securities.Company, statements.Snapshot, error) {
		s := statements.Select(b.Facts, cutoff)
		if revised {
			f := s.Periods[0].Facts["revenue"]
			f.Value = "999999999"
			s.Periods[0].Facts["revenue"] = f
		}
		return b.Company, s, nil
	}}
	h := a.routes()
	const root = "/api/companies/0000000000"
	const asOf = "?asOf=2025-03-01T23:59:59Z"
	var view researchView
	apiCall(t, h, "GET", root+asOf, nil, 200, &view)
	cfg := valuation.Assumptions{Years: 5, Bear: .01, Base: .05, Bull: .09, Margin: .18, Tax: .25, Reinvestment: .30, WACC: .1, Terminal: .02, ExcessCash: 20000000, Debt: 42000000, OtherClaims: 0, Shares: 10000000, Price: 32}
	var expected preview
	apiCall(t, h, "POST", root+"/valuation"+asOf, cfg, 200, &expected)
	origins := map[string]choice{}
	for _, k := range assumptionKeys {
		origins[k] = choice{Kind: "manual"}
	}
	reserve := 10.
	origins["excessCash"] = choice{Kind: "worksheet", ReserveMillions: &reserve}
	req := map[string]any{"name": "Annual review", "priceDate": "2025-02-28", "basisHash": view.BasisHash, "previewHash": expected.PreviewHash, "origins": origins, "assumptions": cfg}
	var entry store.ValuationEntry
	apiCall(t, h, "POST", root+"/valuations"+asOf, req, 201, &entry)
	apiCall(t, h, "POST", root+"/valuations"+asOf, req, 409, nil)
	// Restart the service-side connection pool and handler before reading the archive.
	dbConfig := db.Config()
	db.Close()
	reopened, e := pgxpool.NewWithConfig(ctx, dbConfig)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(reopened.Close)
	a.db = reopened
	revised = true
	h = a.routes()
	var list []store.ValuationEntry
	apiCall(t, h, "GET", root+"/valuations", nil, 200, &list)
	if len(list) != 1 || list[0].ID != entry.ID {
		t.Fatal(list)
	}
	path := fmt.Sprintf("%s/valuations/%d", root, entry.ID)
	var saved savedDocument
	apiCall(t, h, "GET", path, nil, 200, &saved)
	if saved.Result.PreviewHash != expected.PreviewHash || saved.Result.Scenarios[1].PerShare != expected.Scenarios[1].PerShare || math.Round(saved.Result.Scenarios[1].PerShare*100) != 3607 || saved.PriceDate != "2025-02-28" || len(saved.Origins["excessCash"].Sources) != 1 || *saved.Origins["excessCash"].ReserveMillions != 10 {
		t.Fatal("archive lost result, quote date or worksheet evidence")
	}
	req["name"] = "Another"
	apiCall(t, h, "POST", root+"/valuations"+asOf, req, 409, nil)
	frozen := fmt.Sprintf("&basisId=%d", entry.ID)
	cfg.WACC = .12
	var changed preview
	apiCall(t, h, "POST", root+"/valuation"+asOf+frozen, cfg, 200, &changed)
	if changed.Input.Value != expected.Input.Value || changed.Scenarios[1].PerShare >= expected.Scenarios[1].PerShare {
		t.Fatal("copy did not use original filing or new discount rate")
	}
	req["assumptions"] = cfg
	req["previewHash"] = changed.PreviewHash
	apiCall(t, h, "POST", root+"/valuations"+asOf+frozen, req, 201, nil)
	apiCall(t, h, "GET", path, nil, 200, &saved)
	if saved.Result.PreviewHash != expected.PreviewHash {
		t.Fatal("original was modified")
	}
	req["priceDate"] = "2025-03-02"
	apiCall(t, h, "POST", root+"/valuations"+asOf+frozen, req, 422, nil)
	req["priceDate"] = "2025-02-28"
	reserve = 5.
	apiCall(t, h, "POST", root+"/valuations"+asOf+frozen, req, 422, nil)
	apiCall(t, h, "GET", fmt.Sprintf("/api/companies/0000000001/valuations/%d", entry.ID), nil, 404, nil)
}

func TestCaptiveFinanceModelReview(t *testing.T) {
	ford := securities.Company{CIK: "0000037996", Name: "Ford Motor", SIC: "3711", Tickers: []string{"F"}}
	if ford.Applicable() || len(ford.ModelReview().Factors) < 2 {
		t.Fatal("Ford requires segment review even with one ticker")
	}
	if _, e := valuation.Calculate(ford, time.Now(), statements.Period{}, valuation.Assumptions{}); e == nil {
		t.Fatal("generic valuation allowed")
	}
	ford.CIK = "0000000001"
	if !ford.Applicable() {
		t.Fatal("industry code alone cannot identify a captive lender")
	}
}

func TestSegmentBridge(t *testing.T) {
	company := securities.Company{CIK: "0000037996", Name: "Ford Motor", SIC: "3711", Tickers: []string{"F"}}
	h := api{snapshot: func(context.Context, string, time.Time) (securities.Company, statements.Snapshot, error) {
		return company, statements.Snapshot{}, nil
	}}.routes()
	const path = "/api/companies/0000037996/segment-bridge?asOf=2025-03-01T00:00:00Z"
	amounts := map[string]float64{"industrialEV": 100e6, "industrialCash": 15e6, "industrialDebt": 40e6, "financeEquity": 20e6, "otherClaims": 5e6, "shares": 10e6}
	var got struct {
		Result valuation.PartsResult `json:"result"`
	}
	apiCall(t, h, "POST", path, amounts, 200, &got)
	if got.Result.IndustrialEquity != 75e6 || got.Result.CombinedEquity != 90e6 || got.Result.PerShare != 9 {
		t.Fatal(got)
	}
	amounts["shares"] = 0
	apiCall(t, h, "POST", path, amounts, 422, nil)
	amounts["shares"] = 10e6
	delete(amounts, "otherClaims")
	apiCall(t, h, "POST", path, amounts, 422, nil)
	amounts["otherClaims"] = 0
	company.CIK = securities.FixtureCIK
	apiCall(t, h, "POST", path, amounts, 422, nil)
}
