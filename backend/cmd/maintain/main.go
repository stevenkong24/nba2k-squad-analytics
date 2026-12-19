// Command maintain does rare work on stored data. It never changes verified games.
package main

import (
	"context"
	"errors"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/lineups"
)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) != 1 || args[0] != "rebuild-lineups" {
		return errors.New("usage: maintain rebuild-lineups")
	}
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()
	n, err := lineups.Rebuild(ctx, pool)
	log.Printf("lineups rebuilt for %d games", n)
	return err
}
