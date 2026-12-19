// Command server runs the squad analytics API.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/builds"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/httpapi"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/players"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/squads"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/uploads"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	time.Local = time.UTC // the API contract promises UTC times
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dsn, addr, uploadDir := os.Getenv("DATABASE_URL"), os.Getenv("HTTP_ADDR"), os.Getenv("UPLOAD_DIR")
	if dsn == "" || addr == "" || uploadDir == "" {
		return errors.New("DATABASE_URL, HTTP_ADDR and UPLOAD_DIR must be set (see .env.example and Makefile)")
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()

	api := httpapi.New(httpapi.Services{Ping: pool.Ping, Players: players.NewService(pool), Squads: squads.NewService(pool),
		Builds: builds.NewService(pool), Uploads: uploads.NewStore(pool, uploadDir)})
	srv := &http.Server{Addr: addr, Handler: api, ReadHeaderTimeout: 5 * time.Second}
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	slog.Info("listening", "addr", addr)

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}
