package players

import (
	"context"
	"fmt"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/audit"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
)

// Import adds a player from another computer under its own ID and returns what was stored. q must belong to a transaction.
func Import(ctx context.Context, q *db.Queries, in Player) (Player, error) {
	row, err := q.ImportPlayer(ctx, db.ImportPlayerParams{ID: in.ID, DisplayName: in.DisplayName, Bio: in.Bio, ArchivedAt: in.ArchivedAt,
		CreatedAt: in.CreatedAt, UpdatedAt: in.UpdatedAt})
	if err != nil {
		return Player{}, fmt.Errorf("import player: %w", err)
	}
	for _, g := range in.Gamertags {
		if err := q.ImportGamertag(ctx, db.ImportGamertagParams{PlayerID: in.ID, Gamertag: g.Gamertag, IsCurrent: g.IsCurrent, CreatedAt: g.CreatedAt}); err != nil {
			return Player{}, fmt.Errorf("import gamertag: %w", err)
		}
	}
	out, err := withGamertags(ctx, q, row)
	if err != nil {
		return Player{}, err
	}
	return out[0], audit.Record(ctx, q, audit.Entry{EntityType: "player", EntityID: in.ID, Action: "imported", After: out[0]})
}
