package dbtest

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	insertGame = `INSERT INTO games (squad_id, edition, ingestion_id, our_score, opponent_score,
		result, ended_early, fingerprint) VALUES ($1, 'nba2k27', $2, $3, $4, $5, $6, $7)`
	insertParticipant = `INSERT INTO game_participants (game_id, side, slot, is_ai, player_id, build_id, position_played)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`
)

func TestGameConstraints(t *testing.T) {
	t.Parallel()
	pool := New(t)
	squad, other := addSquad(t, pool, "A"), addSquad(t, pool, "B")
	ingestion := addIngestion(t, pool, squad)
	game := insertID(t, pool, insertGame, squad, ingestion, 70, 62, "win", false, "same")

	rejects(t, pool, uniqueViolation, insertGame, squad, ingestion, 70, 62, "win", false, nil)
	rejects(t, pool, uniqueViolation, insertGame, squad, addIngestion(t, pool, squad), 70, 62, "win", false, "same")
	rejects(t, pool, foreignKeyViolation, insertGame, other, addIngestion(t, pool, squad), 70, 62, "win", false, nil)
	rejects(t, pool, checkViolation, insertGame, squad, addIngestion(t, pool, squad), 62, 70, "win", false, nil)
	rejects(t, pool, checkViolation, insertGame, squad, addIngestion(t, pool, squad), 70, 70, "win", false, nil)
	exec(t, pool, insertGame, squad, addIngestion(t, pool, squad), 10, 12, "win", true, nil)
	exec(t, pool, "UPDATE games SET voided_at = now() WHERE id = $1", game)
	exec(t, pool, insertGame, squad, addIngestion(t, pool, squad), 70, 62, "win", false, "same")

	one, two := addPlayer(t, pool, "One"), addPlayer(t, pool, "Two")
	guard, big := addBuild(t, pool, one, "Guard", "PG"), addBuild(t, pool, two, "Big", "C")
	rejects(t, pool, foreignKeyViolation, insertParticipant, game, "ours", 1, false, one, big, "PG")
	rejects(t, pool, checkViolation, insertParticipant, game, "ours", 1, false, one, nil, "PG")
	rejects(t, pool, checkViolation, insertParticipant, game, "ours", 1, false, one, guard, nil)
	rejects(t, pool, checkViolation, insertParticipant, game, "ours", 1, false, nil, guard, "PG")
	rejects(t, pool, checkViolation, insertParticipant, game, "ours", 1, true, one, guard, "PG")
	rejects(t, pool, checkViolation, insertParticipant, game, "ours", 6, false, nil, nil, nil)
	exec(t, pool, insertParticipant, game, "ours", 1, false, one, guard, "C") // not the build's position
	rejects(t, pool, uniqueViolation, insertParticipant, game, "ours", 2, false, one, guard, "PG")
	rejects(t, pool, uniqueViolation, insertParticipant, game, "ours", 1, false, two, big, "C")
	exec(t, pool, insertParticipant, game, "ours", 3, true, nil, nil, nil)
	exec(t, pool, insertParticipant, game, "ours", 4, false, nil, nil, nil)
	exec(t, pool, insertParticipant, game, "opponent", 1, false, nil, nil, nil)

	const leave = "UPDATE game_participants SET left_early = $3 WHERE game_id = $1 AND side || slot = $2"
	exec(t, pool, leave, game, "ours1", "graded_out")
	exec(t, pool, leave, game, "ours1", "fouled_out")
	rejects(t, pool, checkViolation, leave, game, "ours1", "bored")
	rejects(t, pool, checkViolation, leave, game, "ours3", "fouled_out")     // an AI player
	rejects(t, pool, checkViolation, leave, game, "ours4", "graded_out")     // a guest
	rejects(t, pool, checkViolation, leave, game, "opponent1", "graded_out") // an opponent

	const stats = `INSERT INTO player_game_stats (participant_id, fgm, fga, tpm)
		SELECT id, $2, $3, $4 FROM game_participants WHERE game_id = $1 AND side = 'ours' AND slot = 1`
	rejects(t, pool, checkViolation, stats, game, 5, 4, nil)
	rejects(t, pool, checkViolation, stats, game, 2, 4, 3)
	rejects(t, pool, checkViolation, stats, game, -1, 4, nil)
	exec(t, pool, stats, game, nil, 4, 1)
	if n := count(t, pool, "SELECT count(*) FROM player_game_stats WHERE fgm IS NULL AND ast IS NULL AND fga = 4"); n != 1 {
		t.Error("a missing statistic was not stored as NULL")
	}
	const team = "INSERT INTO game_team_stats (game_id, side, fgm, fga) VALUES ($1, $2, $3, $4)"
	exec(t, pool, team, game, "ours", 29, 50)
	rejects(t, pool, checkViolation, team, game, "opponent", 51, 50)
}

func count(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) (n int) {
	t.Helper()
	if err := pool.QueryRow(t.Context(), sql, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return n
}
