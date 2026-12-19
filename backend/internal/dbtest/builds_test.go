package dbtest

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

const foreignKeyViolation = "23503"

func addPlayer(t *testing.T, pool *pgxpool.Pool, name string) string {
	t.Helper()
	return insertID(t, pool, "INSERT INTO players (display_name) VALUES ($1)", name)
}

func addBuild(t *testing.T, pool *pgxpool.Pool, player, nickname, position string) string {
	t.Helper()
	return insertID(t, pool, "INSERT INTO builds (player_id, edition, nickname, position) VALUES ($1, 'nba2k27', $2, $3)",
		player, nickname, position)
}

func TestBuildConstraints(t *testing.T) {
	t.Parallel()
	pool := New(t)
	const add = "INSERT INTO builds (player_id, edition, nickname, position) VALUES ($1, 'nba2k27', $2, $3)"
	const set = "INSERT INTO build_attributes (build_id, edition, key, value) VALUES ($1, $2, $3, $4)"
	one, two := addPlayer(t, pool, "One"), addPlayer(t, pool, "Two")
	build := addBuild(t, pool, one, "Sniper", "SG")
	addBuild(t, pool, one, "Slasher", "SG")
	addBuild(t, pool, two, "Sniper", "SG")

	rejects(t, pool, uniqueViolation, add, one, "SNIPER", "PG")
	rejects(t, pool, checkViolation, add, one, " ", "PG")
	rejects(t, pool, checkViolation, add, one, "Guard", "G")
	exec(t, pool, "UPDATE builds SET archived_at = now() WHERE id = $1", build)
	exec(t, pool, add, one, "Sniper", "SG")

	exec(t, pool, set, build, "nba2k27", "steal", 93)
	rejects(t, pool, uniqueViolation, set, build, "nba2k27", "steal", 94)
	rejects(t, pool, foreignKeyViolation, set, build, "nba2k27", "dribbling", 80)
	rejects(t, pool, checkViolation, set, build, "nba2k27", "block", 100)

	// Another edition has its own attributes, and adding one needs no schema change.
	exec(t, pool, "INSERT INTO game_editions VALUES ('next', 'Next')")
	exec(t, pool, "INSERT INTO attribute_definitions VALUES ('next', 'dribbling', 'Dribbling', 'playmaking', 25, 99, 1)")
	rejects(t, pool, foreignKeyViolation, set, build, "next", "dribbling", 80)

	var attributes, categories int
	if err := pool.QueryRow(t.Context(), `SELECT count(*), count(DISTINCT category) FROM attribute_definitions
		WHERE edition = 'nba2k27'`).Scan(&attributes, &categories); err != nil {
		t.Fatal(err)
	}
	if attributes != 21 || categories != 6 {
		t.Errorf("got %d attributes in %d categories", attributes, categories)
	}
}
