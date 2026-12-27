package matchups

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
)

// Import records what is known about the matchups of an imported game and returns how they read now. An assumed matchup is
// worked out when read, so it is not stored. q must belong to a transaction.
func Import(ctx context.Context, q *db.Queries, squadID, gameID pgtype.UUID, in Assignments) (Assignments, error) {
	for _, d := range in.Defenders {
		var opponents []pgtype.UUID
		// A defender without a possible opponent is also unavailable, without a record. Classify tells the two apart by the reason.
		switch {
		case d.Classification == Confirmed:
			opponents = d.OpponentIDs
		case d.Classification == Unavailable && d.Reason == "marked_unknown":
			opponents = []pgtype.UUID{{}} // one row that names nobody
		}
		for _, o := range opponents {
			if err := q.InsertAssignment(ctx, db.InsertAssignmentParams{GameID: gameID, DefenderParticipantID: d.ParticipantID,
				OpponentParticipantID: o, Status: string(d.Classification)}); err != nil {
				return Assignments{}, fmt.Errorf("import assignment: %w", err)
			}
		}
	}
	game, err := q.GetGame(ctx, db.GetGameParams{SquadID: squadID, ID: gameID})
	return load(ctx, q, game, err)
}
