package builds

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
)

// Import adds a build from another computer under its own ID and returns what was stored. q must belong to a transaction, and
// the player and the ingestion must exist.
func Import(ctx context.Context, q *db.Queries, in Build) (Build, error) {
	return change(ctx, q, "imported", func() (*Build, pgtype.UUID, error) {
		if _, err := q.ImportBuild(ctx, db.ImportBuildParams{ID: in.ID, PlayerID: in.PlayerID, Edition: in.Edition, Nickname: in.Nickname,
			Position: in.Position, HeightIn: in.HeightIn, WeightLb: in.WeightLb, WingspanIn: in.WingspanIn, Overall: in.Overall,
			IngestionID: in.IngestionID, ArchivedAt: in.ArchivedAt, CreatedAt: in.CreatedAt, UpdatedAt: in.UpdatedAt}); err != nil {
			return nil, in.ID, fmt.Errorf("import build: %w", err)
		}
		ratings := db.InsertBuildAttributesParams{BuildID: in.ID, Edition: in.Edition}
		for _, key := range slices.Sorted(maps.Keys(in.Attributes)) {
			if v := in.Attributes[key]; v != nil {
				ratings.Keys, ratings.Ratings = append(ratings.Keys, key), append(ratings.Ratings, *v)
			}
		}
		if err := q.InsertBuildAttributes(ctx, ratings); err != nil {
			return nil, in.ID, fmt.Errorf("import build attributes: %w", err)
		}
		return nil, in.ID, nil
	})
}
