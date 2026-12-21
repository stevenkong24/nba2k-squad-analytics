package dbtest

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgreSQL error codes for rejected data.
const (
	uniqueViolation = "23505"
	checkViolation  = "23514"
	raised          = "P0001"
)

func exec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func rejects(t *testing.T, pool *pgxpool.Pool, code, sql string, args ...any) {
	t.Helper()
	_, err := pool.Exec(t.Context(), sql, args...)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != code {
		t.Errorf("%s %v: want error %s, got %v", sql, args, code, err)
	}
}

func insertID(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(t.Context(), sql+" RETURNING id::text", args...).Scan(&id); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return id
}

func TestIdentityConstraints(t *testing.T) {
	t.Parallel()
	pool := New(t)
	const (
		addPlayer = "INSERT INTO players (display_name) VALUES ($1)"
		addSquad  = "INSERT INTO squads (name) VALUES ($1)"
		addTag    = "INSERT INTO player_gamertags (player_id, gamertag, is_current) VALUES ($1, $2, $3)"
		join      = "INSERT INTO squad_memberships (squad_id, player_id) VALUES ($1, $2)"
	)
	one, two := insertID(t, pool, addPlayer, "One"), insertID(t, pool, addPlayer, "Two")

	exec(t, pool, addTag, one, "Tag_One", true)
	rejects(t, pool, uniqueViolation, addTag, two, "tag_one", true)

	rejects(t, pool, uniqueViolation, addTag, one, "Second_Current", true)
	exec(t, pool, addTag, one, "Former", false)

	for _, tag := range []string{"", " ", " padded", "AI Player"} {
		rejects(t, pool, checkViolation, addTag, two, tag, true)
	}
	for _, blank := range []string{"", "  "} {
		rejects(t, pool, checkViolation, addPlayer, blank)
		rejects(t, pool, checkViolation, addSquad, blank)
	}

	squadA, squadB := insertID(t, pool, addSquad, "A"), insertID(t, pool, addSquad, "B")
	exec(t, pool, join, squadA, one)
	exec(t, pool, join, squadB, one)
	rejects(t, pool, uniqueViolation, join, squadA, one)
	exec(t, pool, "UPDATE squad_memberships SET left_at = now() WHERE squad_id = $1", squadA)
	exec(t, pool, join, squadA, one)
}

func TestScreenshotTime(t *testing.T) {
	t.Parallel()
	pool := New(t)
	for name, want := range map[string]string{
		"NBA 2K27 (XBOX Series X_S)-2026_12_20-05_36_01.png": "2026-12-20 05:36:01+00",
		"NBA 2K27 (XBOX Series X_S)-2026_12_20-05_36_01.PNG": "2026-12-20 05:36:01+00",
		"x-2026_02_30-05_36_01.png":                          "", // no such day
		"x-2026_12_20-25_36_01.png":                          "", // no such hour
		"box score.png":                                      "",
		"x-2026_12_20-05_36_01.png.txt":                      "",
	} {
		var got *string
		q := "SELECT to_char(screenshot_time($1) AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI:SS') || '+00'"
		if err := pool.QueryRow(t.Context(), q, name).Scan(&got); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if (got == nil) != (want == "") || got != nil && *got != want {
			t.Errorf("%s: got %v, want %q", name, got, want)
		}
	}
}
