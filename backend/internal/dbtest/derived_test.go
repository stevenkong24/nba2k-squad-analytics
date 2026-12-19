package dbtest

import "testing"

func TestDataRevision(t *testing.T) {
	t.Parallel()
	pool := New(t)
	squad, other := addSquad(t, pool, "A"), addSquad(t, pool, "B")
	addGame(t, pool, other)
	revision := func(squad string) int {
		t.Helper()
		return count(t, pool, "SELECT data_revision FROM squads WHERE id = $1", squad)
	}
	untouched := revision(other)

	ingestion := addIngestion(t, pool, squad)
	var game, defender, opponent string
	raises := func(name string, change func()) {
		t.Helper()
		before := revision(squad)
		change()
		if revision(squad) <= before {
			t.Errorf("%s did not raise the revision", name)
		}
	}
	run := func(name, sql string, args ...any) {
		t.Helper()
		raises(name, func() { exec(t, pool, sql, args...) })
	}
	raises("insert game", func() { game = insertID(t, pool, insertGame, squad, ingestion, 70, 62, "win", false, nil) })
	raises("insert participant", func() {
		defender = insertID(t, pool, insertParticipant, game, "ours", 1, false, nil, nil, nil)
	})
	opponent = insertID(t, pool, insertParticipant, game, "opponent", 1, false, nil, nil, nil)
	run("insert statistics", "INSERT INTO player_game_stats (participant_id, pts) VALUES ($1, 5)", defender)
	run("insert team statistics", "INSERT INTO game_team_stats (game_id, side, pts) VALUES ($1, 'ours', 70)", game)
	run("insert assignment", insertAssignment, game, defender, opponent, "confirmed")

	// A rollback takes the new revision back too.
	before := revision(squad)
	tx, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(t.Context(), "UPDATE games SET our_score = 99 WHERE id = $1", game); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(t.Context()); err != nil {
		t.Fatal(err)
	}
	if revision(squad) != before {
		t.Error("a rollback kept the raised revision")
	}

	exec(t, pool, "INSERT INTO analytics_snapshots VALUES ($1, 'squad', '', 1, 1, 1, '{}')", squad)
	lineup := insertID(t, pool, "INSERT INTO lineups (squad_id, size, signature) VALUES ($1, 2, 'x')", squad)
	exec(t, pool, "INSERT INTO lineup_games VALUES ($1, $2)", lineup, game)
	rejects(t, pool, uniqueViolation, "INSERT INTO lineups (squad_id, size, signature) VALUES ($1, 2, 'x')", squad)
	rejects(t, pool, checkViolation, "INSERT INTO lineups (squad_id, size, signature) VALUES ($1, 5, 'y')", squad)
	exec(t, pool, "DELETE FROM analytics_snapshots")
	exec(t, pool, "DELETE FROM lineups")
	if n := count(t, pool, `SELECT (SELECT count(*) FROM games) + (SELECT count(*) FROM game_participants)
		+ (SELECT count(*) FROM player_game_stats)`); n != 5 {
		t.Errorf("deleting derived rows changed the source data: %d rows", n)
	}

	run("update game", "UPDATE games SET our_score = 71 WHERE id = $1", game)
	run("update participant", "UPDATE game_participants SET gamertag = 'x' WHERE id = $1", defender)
	run("update statistics", "UPDATE player_game_stats SET pts = 6 WHERE participant_id = $1", defender)
	run("update team statistics", "UPDATE game_team_stats SET pts = 71 WHERE game_id = $1", game)
	run("update assignment", "UPDATE defensive_assignments SET note = 'x' WHERE game_id = $1", game)
	run("delete assignment", "DELETE FROM defensive_assignments WHERE game_id = $1", game)
	run("delete team statistics", "DELETE FROM game_team_stats WHERE game_id = $1", game)
	run("delete statistics", "DELETE FROM player_game_stats WHERE participant_id = $1", defender)
	run("delete participant", "DELETE FROM game_participants WHERE game_id = $1", game)
	run("delete game", "DELETE FROM games WHERE id = $1", game)

	if revision(other) != untouched {
		t.Error("another squad's revision changed")
	}
}
