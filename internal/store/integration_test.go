package store_test

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"hypnoshroom.local/research/datasets"
	"hypnoshroom.local/research/internal/jobs"
	"hypnoshroom.local/research/internal/providers"
	"hypnoshroom.local/research/internal/store"
	"hypnoshroom.local/research/migrations"
	"os"
	"testing"
	"time"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL required for PostgreSQL integration")
	}
	ctx := context.Background()
	admin, e := pgxpool.New(ctx, dsn)
	if e != nil {
		t.Fatal(e)
	}
	schema := fmt.Sprintf("test_research_%d", time.Now().UnixNano())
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
func TestPostgresImportAndRevision(t *testing.T) {
	db := testPool(t)
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		if e := migrations.Apply(ctx, db); e != nil {
			t.Fatal(e)
		}
	}
	b, e := (providers.EDGAR{Reader: datasets.Reader{}, Source: "fixture"}).Load(ctx, "0000000000", func(context.Context, providers.Document) error { return nil })
	if e != nil {
		t.Fatal(e)
	}
	// A cover-page date rarely coincides with a fiscal year end.
	f := b.Facts[0]
	f.Metric = "shares_outstanding"
	f.Tag = "dei:EntityCommonStockSharesOutstanding"
	f.Unit = "shares"
	f.Start = ""
	f.End = "2024-04-24"
	f.Filed = "2024-05-01"
	f.Form = "10-Q"
	f.Accession = "0000000000-24-000088"
	f.Value = "10000001"
	f.Available = time.Date(2024, 5, 1, 0, 0, 0, 0, time.UTC)
	b.Facts = append(b.Facts, f)
	for i := 0; i < 2; i++ {
		id, e := jobs.Enqueue(ctx, db, b.Company.CIK)
		if e != nil {
			t.Fatal(e)
		}
		same, e := jobs.Enqueue(ctx, db, b.Company.CIK)
		if e != nil || id != same {
			t.Fatal("duplicate active job", id, same, e)
		}
		conn, e := db.Acquire(ctx)
		if e != nil {
			t.Fatal(e)
		}
		e = store.Save(ctx, conn, b, id)
		conn.Release()
		if e != nil {
			t.Fatal(e)
		}
		j, e := jobs.Get(ctx, db, id)
		if e != nil || j.Status != "succeeded" {
			t.Fatal(j, e)
		}
	}
	var count int
	if e = db.QueryRow(ctx, "SELECT count(*) FROM observation").Scan(&count); e != nil || count != 86 {
		t.Fatal(count, e)
	}
	companies, e := store.Companies(ctx, db)
	if e != nil || len(companies) != 1 {
		t.Fatal(companies, e)
	}
	for _, s := range []struct {
		month time.Month
		want  string
	}{{time.March, "46000000"}, {time.May, "44000000"}} {
		c, p, e := store.Snapshot(ctx, db, b.Company.CIK, time.Date(2024, s.month, 1, 0, 0, 0, 0, time.UTC))
		if e != nil || c.CIK != b.Company.CIK || len(p.Periods) != 5 || p.Periods[0].Facts["operating_income"].Value != s.want {
			t.Fatal(c, p, e)
		}
		if s.month == time.March && p.ReportedShares != nil {
			t.Error("future quarterly shares visible")
		}
		if s.month == time.May && (p.ReportedShares == nil || p.ReportedShares.Value != "10000001") {
			t.Error("missing dated quarterly shares")
		}

	}
}
