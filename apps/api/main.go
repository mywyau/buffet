package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"hypnoshroom.local/research/internal/fundamentals"
	"hypnoshroom.local/research/internal/jobs"
	"hypnoshroom.local/research/internal/securities"
	"hypnoshroom.local/research/internal/statements"
	"hypnoshroom.local/research/internal/store"
	"hypnoshroom.local/research/internal/valuation"

	"io"
	"log/slog"
	"mime"
	"net/http"
	"os"
	"os/signal"
	"regexp"
	"strconv"
	"syscall"
	"time"
)

type api struct {
	db       *pgxpool.Pool
	objects  store.Objects
	snapshot func(context.Context, string, time.Time) (securities.Company, statements.Snapshot, error)
}
type periodView struct {
	statements.Period
	Metrics []fundamentals.Metric `json:"metrics"`
}

func send(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if e := json.NewEncoder(w).Encode(v); e != nil {
		slog.Error("encode response", "error", e)
	}
}
func fail(w http.ResponseWriter, status int, msg string) {
	send(w, status, map[string]string{"error": msg})
}
func dbError(w http.ResponseWriter, e error) {
	if errors.Is(e, pgx.ErrNoRows) {
		fail(w, 404, "Record not found")
		return
	}
	slog.Error("storage error", "error", e)
	fail(w, 503, "Research store unavailable")
}
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if media != "application/json" {
		fail(w, 415, "Use application/json")
		return false
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		fail(w, 400, "Invalid JSON or unexpected field")
		return false
	}
	if d.Decode(new(any)) != io.EOF {
		fail(w, 400, "Expected one JSON object")
		return false
	}
	return true
}
func (a api) history(w http.ResponseWriter, r *http.Request) (securities.Company, statements.Snapshot, time.Time, bool) {
	var c securities.Company
	var t time.Time
	var e error
	cik := r.PathValue("cik")
	if !securities.ValidCIK(cik) {
		fail(w, 400, "Expected ten-digit CIK")
		return c, statements.Snapshot{}, t, false
	}
	if t, e = time.Parse(time.RFC3339, r.URL.Query().Get("asOf")); e != nil {
		fail(w, 400, "asOf must be an RFC 3339 timestamp")
		return c, statements.Snapshot{}, t, false
	}
	t = t.UTC()
	c, periods, e := a.snapshot(r.Context(), cik, t)
	if e != nil {
		dbError(w, e)
		return c, statements.Snapshot{}, t, false
	}
	return c, periods, t, true
}
func (a api) routes() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if e := a.db.Ping(r.Context()); e != nil {
			dbError(w, e)
			return
		}
		send(w, 200, map[string]string{"status": "ready"})
	})
	m.HandleFunc("GET /api/companies", func(w http.ResponseWriter, r *http.Request) {
		cs, e := store.Companies(r.Context(), a.db)
		if e != nil {
			dbError(w, e)
			return
		}
		send(w, 200, cs)
	})
	m.HandleFunc("GET /api/companies/{cik}", func(w http.ResponseWriter, r *http.Request) {
		v, ok := a.basis(w, r)
		if ok {
			send(w, 200, v)
		}
	})
	m.HandleFunc("POST /api/companies/{cik}/valuation", func(w http.ResponseWriter, r *http.Request) {
		var fields map[string]*json.RawMessage
		if !decode(w, r, &fields) {
			return
		}
		v, ok := a.basis(w, r)
		if !ok {
			return
		}
		result, ok := calculate(w, v, fields)
		if ok {
			send(w, 200, result)
		}
	})
	m.HandleFunc("POST /api/companies/{cik}/segment-bridge", func(w http.ResponseWriter, r *http.Request) {
		var inputs valuation.PartsInputs
		if !decode(w, r, &inputs) {
			return
		}
		c, _, t, ok := a.history(w, r)
		if !ok {
			return
		}
		parts, e := valuation.CombineParts(c, inputs)
		if e != nil {
			fail(w, 422, e.Error())
			return
		}
		send(w, 200, map[string]any{"asOf": t, "cik": c.CIK, "model": "Industrial and finance segment bridge / 1.0", "inputs": inputs, "result": parts})
	})
	m.HandleFunc("POST /api/companies/{cik}/valuations", a.saveValuation)
	m.HandleFunc("GET /api/companies/{cik}/valuations", func(w http.ResponseWriter, r *http.Request) {
		cik := r.PathValue("cik")
		if !securities.ValidCIK(cik) {
			fail(w, 400, "Expected ten-digit CIK")
			return
		}
		entries, e := store.ListValuations(r.Context(), a.db, cik)
		if e != nil {
			dbError(w, e)
			return
		}
		send(w, 200, entries)
	})
	m.HandleFunc("GET /api/companies/{cik}/valuations/{id}", func(w http.ResponseWriter, r *http.Request) {
		if d, ok := a.readDocument(w, r, r.PathValue("id")); ok {
			send(w, 200, d)
		}
	})
	m.HandleFunc("POST /api/imports", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			CIK string `json:"cik"`
		}
		if !decode(w, r, &req) {
			return
		}
		if !securities.ValidCIK(req.CIK) {
			fail(w, 400, "Expected ten-digit CIK")
			return
		}
		id, e := jobs.Enqueue(r.Context(), a.db, req.CIK)
		if e != nil {
			dbError(w, e)
			return
		}
		send(w, 202, map[string]int64{"id": id})
	})
	m.HandleFunc("GET /api/imports/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, e := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if e != nil || id < 1 {
			fail(w, 400, "Invalid job ID")
			return
		}
		j, e := jobs.Get(r.Context(), a.db, id)
		if e != nil {
			dbError(w, e)
			return
		}
		send(w, 200, j)
	})
	hashPattern := regexp.MustCompile("^[0-9a-f]{64}$")
	m.HandleFunc("GET /api/raw/{hash}", func(w http.ResponseWriter, r *http.Request) {
		h := r.PathValue("hash")
		if !hashPattern.MatchString(h) {
			fail(w, 400, "Invalid digest")
			return
		}
		var exists bool
		e := a.db.QueryRow(r.Context(), "SELECT EXISTS(SELECT FROM raw_document WHERE hash=$1)", h).Scan(&exists)
		if e != nil {
			dbError(w, e)
			return
		}
		if !exists {
			fail(w, 404, "No captured document")
			return
		}
		b, e := a.objects.Get(r.Context(), h)
		if e != nil {
			dbError(w, e)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", h+".json"))
		w.Write(b)
	})
	return m
}
func run(ctx context.Context) error {
	db, e := store.Open(ctx)
	if e != nil {
		return e
	}
	defer db.Close()
	a := api{db, store.LocalObjects(), func(ctx context.Context, cik string, t time.Time) (securities.Company, statements.Snapshot, error) {
		return store.Snapshot(ctx, db, cik, t)
	}}
	srv := http.Server{Addr: ":8080", Handler: a.routes(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 90 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		<-ctx.Done()
		c, done := context.WithTimeout(context.Background(), 5*time.Second)
		defer done()
		srv.Shutdown(c)
	}()
	slog.Info("research API listening", "address", srv.Addr)
	return srv.ListenAndServe()
}
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	ctx, done := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer done()
	if e := run(ctx); e != nil && !errors.Is(e, http.ErrServerClosed) {
		slog.Error("API stopped", "error", e)
		os.Exit(1)
	}
}
