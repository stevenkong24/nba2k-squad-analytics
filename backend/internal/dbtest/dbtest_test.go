package dbtest

import (
	"testing"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
)

func TestSeededEdition(t *testing.T) {
	t.Parallel()
	editions, err := db.New(New(t)).ListGameEditions(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(editions) != 1 || editions[0].Code != "nba2k27" {
		t.Fatalf("got %+v", editions)
	}
}

func TestDatabasesAreIsolated(t *testing.T) {
	t.Parallel()
	a, b := New(t), New(t)
	if _, err := a.Exec(t.Context(), "INSERT INTO game_editions VALUES ('other', 'Other')"); err != nil {
		t.Fatal(err)
	}
	editions, err := db.New(b).ListGameEditions(t.Context())
	if err != nil || len(editions) != 1 {
		t.Fatalf("change leaked between databases: %+v, %v", editions, err)
	}
}

// Every migration must work up, down and up again, and leave nothing behind when undone.
func TestMigrationsUpDownUp(t *testing.T) {
	t.Parallel()
	pool := create(t)
	p, ctx := provider(t, pool), t.Context()
	for range p.ListSources() {
		for _, step := range []struct {
			name string
			run  func() error
		}{
			{"up", func() error { _, err := p.UpByOne(ctx); return err }},
			{"down", func() error { _, err := p.Down(ctx); return err }},
			{"up again", func() error { _, err := p.UpByOne(ctx); return err }},
		} {
			if err := step.run(); err != nil {
				t.Fatalf("%s: %v", step.name, err)
			}
		}
	}
	if _, err := p.DownTo(ctx, 0); err != nil {
		t.Fatalf("down to zero: %v", err)
	}
	var left int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM pg_tables WHERE schemaname = 'public' AND tablename <> 'goose_db_version')
		+ (SELECT count(*) FROM pg_proc WHERE pronamespace = 'public'::regnamespace)`).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 0 {
		t.Fatalf("%d tables or functions remain after undoing every migration", left)
	}
}
