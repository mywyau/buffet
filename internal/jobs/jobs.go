package jobs

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"hypnoshroom.local/research/internal/providers"
	"hypnoshroom.local/research/internal/securities"
	"hypnoshroom.local/research/internal/store"
	"log/slog"
	"time"
)

type Job struct {
	ID       int64  `json:"id"`
	CIK      string `json:"cik"`
	Provider string `json:"provider"`
	Status   string `json:"status"`
	Detail   string `json:"detail"`
}

func Enqueue(ctx context.Context, db *pgxpool.Pool, cik string) (int64, error) {
	if !securities.ValidCIK(cik) {
		return 0, errors.New("expected ten-digit CIK")
	}
	p := "sec"
	if cik == securities.FixtureCIK {
		p = "fixture"
	}
	var id int64
	err := db.QueryRow(ctx, `INSERT INTO import_job(cik,provider) VALUES($1,$2) ON CONFLICT(cik,provider) WHERE status IN ('queued','running') DO UPDATE SET cik=excluded.cik RETURNING id`, cik, p).Scan(&id)
	return id, err
}
func Get(ctx context.Context, db *pgxpool.Pool, id int64) (Job, error) {
	var j Job
	e := db.QueryRow(ctx, "SELECT id,cik,provider,status,detail FROM import_job WHERE id=$1", id).Scan(&j.ID, &j.CIK, &j.Provider, &j.Status, &j.Detail)
	return j, e
}
func Run(ctx context.Context, db *pgxpool.Pool, sources map[string]providers.Provider, archive providers.Archive) error {
	// Hold the worker lock on the same connection used to commit imports. A disconnected worker cannot commit stale work.
	conn, e := db.Acquire(ctx)
	if e != nil {
		return e
	}
	defer conn.Release()
	var locked bool
	if e = conn.QueryRow(ctx, "SELECT pg_try_advisory_lock(81729317)").Scan(&locked); e != nil {
		return e
	}
	if !locked {
		return errors.New("another importer is active")
	}
	defer conn.Exec(context.Background(), "SELECT pg_advisory_unlock(81729317)")
	if _, e = conn.Exec(ctx, "UPDATE import_job SET status='queued',started_at=NULL WHERE status='running'"); e != nil {
		return e
	}
	_, e = conn.Exec(ctx, `INSERT INTO import_job(cik,provider) SELECT '0000000000','fixture' WHERE NOT EXISTS(SELECT FROM company WHERE source='fixture') ON CONFLICT DO NOTHING`)
	if e != nil {
		return e
	}
	for ctx.Err() == nil {
		var id int64
		var cik, p string
		e = conn.QueryRow(ctx, `UPDATE import_job SET status='running',started_at=now() WHERE id=(SELECT id FROM import_job WHERE status='queued' ORDER BY id LIMIT 1) RETURNING id,cik,provider`).Scan(&id, &cik, &p)
		if errors.Is(e, pgx.ErrNoRows) {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Second):
			}
			continue
		}
		if e != nil {
			return e
		}
		source := sources[p]
		if source == nil {
			e = fmt.Errorf("configure SEC_USER_AGENT with organization and contact email and restart the worker")
		} else {
			var b providers.Bundle
			jobCtx, cancel := context.WithTimeout(ctx, 15*time.Minute)
			b, e = source.Load(jobCtx, cik, archive)
			if e == nil {
				e = store.Save(jobCtx, conn, b, id)
			}
			cancel()
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if e != nil {
			slog.Error("import failed", "job", id, "cik", cik, "error", e)
			if _, e = conn.Exec(ctx, "UPDATE import_job SET status='failed',detail=$2,finished_at=now() WHERE id=$1", id, e.Error()); e != nil {
				return e
			}
		} else {
			slog.Info("import complete", "job", id, "cik", cik)
		}
	}
	return ctx.Err()
}
