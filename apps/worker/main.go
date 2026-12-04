package main

import (
	"context"
	"errors"
	"hypnoshroom.local/research/datasets"
	"hypnoshroom.local/research/internal/jobs"
	"hypnoshroom.local/research/internal/providers"
	"hypnoshroom.local/research/internal/store"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"
)

func run(ctx context.Context) error {
	db, e := store.Open(ctx)
	if e != nil {
		return e
	}
	defer db.Close()
	sources := map[string]providers.Provider{"fixture": providers.EDGAR{Reader: datasets.Reader{}, Source: "fixture"}}
	if agent := os.Getenv("SEC_USER_AGENT"); agent != "" {
		reader, e := providers.NewHTTPReader(agent)
		if e != nil {
			return e
		}
		sources["sec"] = providers.EDGAR{Reader: reader, Source: "sec"}
	}
	objects := store.LocalObjects()
	for i := 0; i < 40; i++ {
		if e = objects.Ready(ctx); e == nil {
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
	if e != nil {
		return e
	}
	return jobs.Run(ctx, db, sources, objects.Put)
}
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		slog.Error("worker stopped", "error", err)
		os.Exit(1)
	}
}
