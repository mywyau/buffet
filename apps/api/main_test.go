package main

import (
	"context"
	"encoding/json"
	"hypnoshroom.local/research/datasets"
	"hypnoshroom.local/research/internal/providers"
	"hypnoshroom.local/research/internal/securities"
	"hypnoshroom.local/research/internal/statements"
	"hypnoshroom.local/research/internal/valuation"
	"math"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFixtureToAPI(t *testing.T) {
	b, e := (providers.EDGAR{Reader: datasets.Reader{}, Source: "fixture"}).Load(context.Background(), securities.FixtureCIK, func(context.Context, providers.Document) error { return nil })
	if e != nil {
		t.Fatal(e)
	}
	a := api{snapshot: func(_ context.Context, _ string, asOf time.Time) (securities.Company, statements.Snapshot, error) {
		return b.Company, statements.Select(b.Facts, asOf), nil
	}}
	h := a.routes()
	call := func(method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	const path = "/api/companies/0000000000"
	const asOf = "?asOf=2025-03-01T23:59:59Z"
	if w := call("GET", path+asOf, ""); w.Code != 200 || !strings.Contains(w.Body.String(), "280000000") {
		t.Fatal(w.Code, w.Body.String())
	}
	snapshot := call("GET", path+asOf, "")
	var refs struct {
		Suggestions []valuation.Suggestion `json:"suggestions"`
	}
	if e := json.Unmarshal(snapshot.Body.Bytes(), &refs); e != nil || len(refs.Suggestions) != 4 {
		t.Fatalf("fixture filing inputs: %+v, %v", refs, e)
	}
	for _, s := range refs.Suggestions {
		if len(s.Sources) == 0 || s.Sources[0].Hash == "" {
			t.Fatal("missing source for", s.Field)
		}
	}
	body := `{"years":5,"bear":0.01,"base":0.05,"bull":0.09,"margin":0.18,"tax":0.25,"reinvestment":0.3,"wacc":0.1,"terminal":0.02,"excessCash":20000000,"debt":42000000,"otherClaims":0,"shares":10000000,"price":32}`
	w := call("POST", path+"/valuation"+asOf, body)
	var r valuation.Result
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &r) != nil || len(r.Scenarios) != 3 || r.Input.Accession == "" {
		t.Fatal(w.Body.String())
	}
	for i, want := range []float64{30.13, 36.07, 42.90} {
		if math.Abs(r.Scenarios[i].PerShare-want) > .005 {
			t.Fatalf("scenario %s: got %f, expected %.2f", r.Scenarios[i].Name, r.Scenarios[i].PerShare, want)
		}
	}
	for _, s := range []struct {
		method, url, body string
		code              int
	}{{"POST", path + "/valuation" + asOf, "{}", 422}, {"POST", path + "/valuation" + asOf, strings.Replace(body, `"otherClaims":0`, `"otherClaims":null`, 1), 422}, {"POST", path + "/valuation?asOf=2017-01-01T00:00:00Z", body, 422}, {"GET", path + "?asOf=yesterday", "", 400}, {"POST", "/api/imports", `{"cik":"broken"}`, 400}} {
		if w := call(s.method, s.url, s.body); w.Code != s.code {
			t.Fatal(s, w.Code)
		}
	}
}
