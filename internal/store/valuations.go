package store

import (
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

type ValuationEntry struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
}

func SaveValuation(ctx context.Context, db *pgxpool.Pool, cik, name string, document json.RawMessage) (v ValuationEntry, err error) {
	err = db.QueryRow(ctx, `INSERT INTO saved_valuation(cik,name,document) VALUES($1,$2,$3) ON CONFLICT(cik,name) DO NOTHING RETURNING id,name,created_at`, cik, name, document).Scan(&v.ID, &v.Name, &v.CreatedAt)
	return
}
func ListValuations(ctx context.Context, db *pgxpool.Pool, cik string) ([]ValuationEntry, error) {
	rows, e := db.Query(ctx, "SELECT id,name,created_at FROM saved_valuation WHERE cik=$1 ORDER BY id DESC", cik)
	if e != nil {
		return nil, e
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[ValuationEntry])
}
func ReadValuation(ctx context.Context, db *pgxpool.Pool, cik string, id int64) (doc json.RawMessage, err error) {
	err = db.QueryRow(ctx, "SELECT document FROM saved_valuation WHERE cik=$1 AND id=$2", cik, id).Scan(&doc)
	return
}
