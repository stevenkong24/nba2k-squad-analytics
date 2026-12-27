package squads

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/audit"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
)

// Imported is a squad from another computer, with what belongs to it.
type Imported struct {
	Squad   Squad          `json:"squad"`
	Members []Member       `json:"members"`
	Goals   []ImportedGoal `json:"goals"`
}

// ImportedGoal is an active goal. The copy does not say when it was set.
type ImportedGoal struct {
	ID        pgtype.UUID `json:"id"`
	Metric    string      `json:"metric"`
	Direction string      `json:"direction"`
	Target    float64     `json:"target"`
}

// Import adds a squad under its own ID through q, which must belong to a transaction. The members must exist.
func Import(ctx context.Context, q *db.Queries, in Imported) error {
	id := in.Squad.ID
	if err := q.ImportSquad(ctx, db.ImportSquadParams(in.Squad)); err != nil {
		return fmt.Errorf("import squad: %w", err)
	}
	for _, m := range in.Members {
		if err := q.ImportMembership(ctx, db.ImportMembershipParams{SquadID: id, PlayerID: m.PlayerID, JoinedAt: m.JoinedAt}); err != nil {
			return fmt.Errorf("import membership: %w", err)
		}
	}
	for _, g := range in.Goals {
		if err := q.ImportGoal(ctx, db.ImportGoalParams{ID: g.ID, SquadID: id, Metric: g.Metric, Direction: g.Direction, Target: g.Target}); err != nil {
			return fmt.Errorf("import goal: %w", err)
		}
	}
	return audit.Record(ctx, q, audit.Entry{SquadID: id, EntityType: "squad", EntityID: id, Action: "imported", After: in})
}
