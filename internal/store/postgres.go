package store

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"hypnoshroom.local/research/internal/providers"
	"hypnoshroom.local/research/internal/securities"
	"hypnoshroom.local/research/internal/statements"
	"hypnoshroom.local/research/migrations"
	"os"
	"time"
)

func Open(ctx context.Context) (*pgxpool.Pool, error) {
	db, e := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if e != nil {
		return nil, e
	}
	if e = migrations.Apply(ctx, db); e != nil {
		db.Close()
		return nil, e
	}
	return db, nil
}

const companyFields = "cik,name,sic,industry,tickers,exchanges,source"

func Companies(ctx context.Context, db *pgxpool.Pool) ([]securities.Company, error) {
	rows, e := db.Query(ctx, "SELECT "+companyFields+" FROM company ORDER BY source,name")
	if e != nil {
		return nil, e
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[securities.Company])
}
func Snapshot(ctx context.Context, db *pgxpool.Pool, cik string, t time.Time) (securities.Company, statements.Snapshot, error) {
	var c securities.Company
	tx, e := db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if e != nil {
		return c, statements.Snapshot{}, e
	}
	defer tx.Rollback(ctx)
	e = tx.QueryRow(ctx, "SELECT "+companyFields+" FROM company WHERE cik=$1", cik).Scan(&c.CIK, &c.Name, &c.SIC, &c.Industry, &c.Tickers, &c.Exchanges, &c.Source)
	if e != nil {
		return c, statements.Snapshot{}, e
	}
	rows, e := tx.Query(ctx, `SELECT metric,taxonomy_tag,unit,coalesce(period_start::text,''),period_end::text,form,accession,filed::text,available_at,availability_basis,value::text,raw_hash,coalesce(submission_hash,''),fy,fp,priority FROM observation WHERE cik=$1 AND available_at<=$2 AND mapping_version=1 AND ((form IN ('10-K','10-K/A') AND (period_start IS NULL OR period_end-period_start BETWEEN 349 AND 379)) OR (metric='shares_outstanding' AND form IN ('10-Q','10-Q/A')))`, cik, t)
	if e != nil {
		return c, statements.Snapshot{}, e
	}
	facts, e := pgx.CollectRows(rows, pgx.RowToStructByPos[statements.Fact])
	if e != nil {
		return c, statements.Snapshot{}, e
	}
	return c, statements.Select(facts, t), tx.Commit(ctx)
}
func Save(ctx context.Context, conn *pgxpool.Conn, b providers.Bundle, job int64) error {
	tx, e := conn.Begin(ctx)
	if e != nil {
		return e
	}
	defer tx.Rollback(ctx)
	c := b.Company
	_, e = tx.Exec(ctx, `INSERT INTO company(cik,name,sic,industry,tickers,exchanges,source) VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(cik) DO UPDATE SET name=excluded.name,sic=excluded.sic,industry=excluded.industry,tickers=excluded.tickers,exchanges=excluded.exchanges,updated_at=now()`, c.CIK, c.Name, c.SIC, c.Industry, c.Tickers, c.Exchanges, c.Source)
	if e != nil {
		return e
	}
	if len(c.Tickers) == 1 {
		if _, e = tx.Exec(ctx, "INSERT INTO security(cik,designation) VALUES($1,'primary listing') ON CONFLICT DO NOTHING", c.CIK); e != nil {
			return e
		}
	}
	for _, d := range b.Docs {
		if _, e = tx.Exec(ctx, "INSERT INTO raw_document(hash,object_key,byte_count) VALUES($1,$2,$3) ON CONFLICT DO NOTHING", d.Hash, d.Hash+".json", len(d.Bytes)); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO source_capture(cik,endpoint,hash) VALUES($1,$2,$3) ON CONFLICT DO NOTHING", c.CIK, d.Endpoint, d.Hash); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO job_document(job_id,endpoint,hash) VALUES($1,$2,$3)", job, d.Endpoint, d.Hash); e != nil {
			return e
		}
	}
	batch := &pgx.Batch{}
	for _, f := range b.Facts {
		batch.Queue(`INSERT INTO observation(cik,metric,taxonomy_tag,priority,period_start,period_end,fy,fp,form,accession,filed,available_at,availability_basis,unit,currency,original_value,value,raw_hash,import_job_id,submission_hash)
 VALUES($1,$2,$3,$4,NULLIF($5,'')::date,$6::text::date,$7,$8,$9,$10,$11::text::date,$12,$13,$14,CASE WHEN $14='USD' THEN 'USD' END,$15::text::numeric,$15::text::numeric,$16,$17,NULLIF($18,'')) ON CONFLICT DO NOTHING`, c.CIK, f.Metric, f.Tag, f.Priority, f.Start, f.End, f.FY, f.FP, f.Form, f.Accession, f.Filed, f.Available, f.Basis, f.Unit, f.Value, f.Hash, job, f.SubmissionHash)
	}
	if e = tx.SendBatch(ctx, batch).Close(); e != nil {
		return e
	}
	_, e = tx.Exec(ctx, "UPDATE import_job SET status='succeeded',finished_at=now(),detail=$2 WHERE id=$1", job, fmt.Sprintf("%d mapped observations processed", len(b.Facts)))
	if e != nil {
		return e
	}
	return tx.Commit(ctx)
}
