package dbtest

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

const insertAssignment = `INSERT INTO defensive_assignments (game_id, defender_participant_id, opponent_participant_id, status)
	VALUES ($1, $2, $3, $4)`

func addGame(t *testing.T, pool *pgxpool.Pool, squad string) string {
	t.Helper()
	return insertID(t, pool, insertGame, squad, addIngestion(t, pool, squad), 70, 62, "win", false, nil)
}

func TestDefensiveAssignmentConstraints(t *testing.T) {
	t.Parallel()
	pool := New(t)
	squad := addSquad(t, pool, "A")
	game, otherGame := addGame(t, pool, squad), addGame(t, pool, squad)
	join := func(game, side string, slot int) string {
		return insertID(t, pool, insertParticipant, game, side, slot, false, nil, nil, nil)
	}
	defender, teammate := join(game, "ours", 1), join(game, "ours", 2)
	first, second, elsewhere := join(game, "opponent", 1), join(game, "opponent", 2), join(otherGame, "opponent", 1)

	rejects(t, pool, checkViolation, insertAssignment, game, defender, first, "assumed")
	rejects(t, pool, foreignKeyViolation, insertAssignment, game, defender, elsewhere, "confirmed")
	rejects(t, pool, foreignKeyViolation, insertAssignment, otherGame, defender, elsewhere, "confirmed")
	rejects(t, pool, foreignKeyViolation, insertAssignment, game, defender, teammate, "confirmed")
	rejects(t, pool, foreignKeyViolation, insertAssignment, game, first, second, "confirmed")
	rejects(t, pool, checkViolation, insertAssignment, game, defender, nil, "confirmed")
	rejects(t, pool, checkViolation, insertAssignment, game, defender, first, "unavailable")

	exec(t, pool, insertAssignment, game, defender, first, "confirmed")
	exec(t, pool, insertAssignment, game, defender, second, "confirmed")
	rejects(t, pool, uniqueViolation, insertAssignment, game, defender, first, "confirmed")
	exec(t, pool, insertAssignment, game, teammate, nil, "unavailable")
	rejects(t, pool, uniqueViolation, insertAssignment, game, teammate, nil, "unavailable")
}
