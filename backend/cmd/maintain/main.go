// Command maintain does rare work on stored data. Only sync changes verified games, as docs/architecture.md describes;
// import-published only fills an empty database.
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/combine"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/lineups"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/published"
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
	if len(args) == 2 && args[0] == "import-published" {
		return importPublished(ctx, args[1], os.Stdout)
	}
	if slices.Equal(args, []string{"sync"}) {
		return sync(ctx, os.Stdin, os.Stdout)
	}
	known := slices.Equal(args, []string{"rebuild-lineups"}) || slices.Equal(args, []string{"verify"}) || slices.Equal(args, []string{"verify", "--repair"})
	if !known {
		return errors.New("usage: maintain rebuild-lineups | verify [--repair] | import-published FILE | sync")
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

// sync gives this computer and the private repository the same data, and asks in the terminal what only a person can decide.
func sync(ctx context.Context, in io.Reader, out io.Writer) error {
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()
	if os.Getenv("UPLOAD_DIR") == "" || os.Getenv("SYNC_DIR") == "" {
		return errors.New("UPLOAD_DIR and SYNC_DIR must be set")
	}
	return combine.Run(ctx, combine.Options{Pool: pool, Repo: os.Getenv("SYNC_REPO"), Dir: os.Getenv("SYNC_DIR"), Password: os.Getenv("SYNC_PASSWORD"),
		Uploads: os.Getenv("UPLOAD_DIR"), Ask: asker(in, out), Out: out})
}

// asker shows both versions of a record and reads which one to keep. Anything but a clear answer is asked again.
func asker(in io.Reader, out io.Writer) func(combine.Question) (combine.Side, error) {
	lines := bufio.NewScanner(in)
	return func(q combine.Question) (combine.Side, error) {
		text := func(v any) string {
			if v == nil {
				return "not recorded"
			}
			return fmt.Sprint(v)
		}
		_, _ = fmt.Fprintf(out, "\n%s.\n", q.Title)
		for _, c := range q.Changes {
			_, _ = fmt.Fprintf(out, "  %s: %s here, %s on the other computer\n", c.Field, text(c.Before), text(c.After))
		}
		for {
			_, _ = fmt.Fprint(out, "Keep the version of (h) here or (o) the other computer? Or (q) quit: ")
			if !lines.Scan() {
				return 0, errors.New("a question was not answered")
			}
			switch strings.ToLower(strings.TrimSpace(lines.Text())) {
			case "h", "here":
				return combine.Here, nil
			case "o", "other":
				return combine.There, nil
			case "q", "quit":
				return 0, errors.New("you quit")
			}
		}
	}
}

// importPublished loads the encrypted copy in file into the empty database.
func importPublished(ctx context.Context, file string, out io.Writer) error {
	password := os.Getenv("SITE_PASSWORD")
	if password == "" {
		return errors.New("SITE_PASSWORD is not set")
	}
	data, err := os.ReadFile(file) //nolint:gosec // the person running the command names it
	if err != nil {
		return err
	}
	bundle, err := published.Open(data, password)
	if err != nil {
		return err
	}
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()
	n, err := published.Import(ctx, pool, bundle)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Imported the copy published at %s: %d squads, %d players, %d builds, %d games (%d voided), %d goals\n",
		bundle.PublishedAt, n.Squads, n.Players, n.Builds, n.Games, n.Voided, n.Goals)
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
