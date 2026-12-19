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
		addTag    = "INSERT INTO player_gamertags (player_id, platform, gamertag, is_current) VALUES ($1, $2, $3, $4)"
		join      = "INSERT INTO squad_memberships (squad_id, player_id) VALUES ($1, $2)"
	)
	one, two := insertID(t, pool, addPlayer, "One"), insertID(t, pool, addPlayer, "Two")

	exec(t, pool, addTag, one, "xbox", "Tag_One", true)
	rejects(t, pool, uniqueViolation, addTag, two, "xbox", "tag_one", true)
	exec(t, pool, addTag, two, "playstation", "tag_one", true)

	rejects(t, pool, uniqueViolation, addTag, one, "xbox", "Second_Current", true)
	exec(t, pool, addTag, one, "xbox", "Former", false)

	for _, tag := range []string{"", " ", " padded", "AI Player"} {
		rejects(t, pool, checkViolation, addTag, two, "xbox", tag, true)
	}
	rejects(t, pool, checkViolation, addTag, two, "dreamcast", "Fine", true)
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
