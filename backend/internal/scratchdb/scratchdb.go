// Package scratchdb makes the throwaway databases of the browser tests and the benchmark.
package scratchdb

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/migrations"
)

// The only databases this package ever drops. frontend/playwright.config.ts uses the first name.
const (
	E2E       = "nba2k_e2e"
	Benchmark = "nba2k_benchmark"
)

func config(dsn, name string) (*pgx.ConnConfig, error) {
	if name != E2E && name != Benchmark {
		return nil, fmt.Errorf("%q is not a throwaway database", name)
	}
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	if cfg.Database != "postgres" {
		return nil, errors.New("TEST_DATABASE_URL must name the postgres maintenance database (see .env.example)")
	}
	return cfg, nil
}

// Drop removes a throwaway database. The address is of the maintenance database on the same server.
func Drop(ctx context.Context, dsn, name string) error {
	cfg, err := config(dsn, name)
	if err != nil {
		return err
	}
	return execute(ctx, cfg, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
}

// Recreate leaves a throwaway database empty and fully migrated.
func Recreate(ctx context.Context, dsn, name string) error {
	if err := Drop(ctx, dsn, name); err != nil {
		return err
	}
	cfg, err := config(dsn, name)
	if err != nil {
		return err
	}
	if err := execute(ctx, cfg, "CREATE DATABASE "+name); err != nil {
		return err
	}
	cfg.Database = name
	conn := stdlib.OpenDB(*cfg)
	defer func() { _ = conn.Close() }()
	p, err := goose.NewProvider(goose.DialectPostgres, conn, migrations.FS)
	if err != nil {
		return err
	}
	_, err = p.Up(ctx)
	return err
}

func execute(ctx context.Context, cfg *pgx.ConnConfig, sql string) error {
	admin, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return err
	}
	defer func() { _ = admin.Close(ctx) }()
	_, err = admin.Exec(ctx, sql)
	return err
}
