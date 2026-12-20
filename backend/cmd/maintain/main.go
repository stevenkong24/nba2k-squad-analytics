// Command maintain does rare work on stored data. It never changes verified games, uploads or audit entries.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/lineups"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/reports"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/uploads"
)

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	time.Local = time.UTC // as in the server, or the times in stored reports look different
	known := slices.Equal(args, []string{"rebuild-lineups"}) || slices.Equal(args, []string{"verify"}) || slices.Equal(args, []string{"verify", "--repair"})
	if !known {
		return errors.New("usage: maintain rebuild-lineups | verify [--repair]")
	}
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()
	if args[0] == "verify" {
		return verify(ctx, pool, os.Getenv("UPLOAD_DIR"), len(args) == 2, os.Stdout)
	}
	n, err := lineups.Rebuild(ctx, pool)
	fmt.Printf("Lineups rebuilt for %d games\n", n)
	return err
}

// verify compares everything derived, and every original screenshot, with its source. It fails when something is wrong
// and was not repaired.
func verify(ctx context.Context, pool *pgxpool.Pool, dir string, repair bool, out io.Writer) error {
	if dir == "" {
		return errors.New("UPLOAD_DIR is not set")
	}
	left := 0
	for _, part := range []struct {
		name       string
		repairable bool
		check      func() ([]string, int, error)
	}{
		{"games with lineups", true, func() ([]string, int, error) { return lineups.Check(ctx, pool, repair) }},
		{"current snapshots", true, func() ([]string, int, error) { return reports.Check(ctx, reports.NewService(pool), repair) }},
		{"original screenshots", false, func() ([]string, int, error) { return uploads.NewStore(pool, dir).Check(ctx) }},
	} {
		problems, checked, err := part.check()
		if err != nil {
			return err
		}
		_, _ = fmt.Fprintf(out, "%d %s checked, %d problems\n", checked, part.name, len(problems))
		for _, p := range problems {
			if repair && part.repairable {
				p += " (repaired)"
			} else {
				left++
			}
			_, _ = fmt.Fprintln(out, "  "+p)
		}
	}
	if left > 0 {
		return fmt.Errorf("%d problems left", left)
	}
	return nil
}
