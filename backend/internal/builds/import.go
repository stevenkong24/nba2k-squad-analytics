package builds

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
)

// Import adds a build from another computer under its own ID and returns what was stored. q must belong to a transaction, and
// the player and the ingestion must exist.
func Import(ctx context.Context, q *db.Queries, in Build) (Build, error) {
	return change(ctx, q, "imported", func() (*Build, pgtype.UUID, error) {
		return nil, in.ID, put(ctx, q, in)
	})
}

// All returns every build, archived or not.
func All(ctx context.Context, q *db.Queries) ([]Build, error) {
	rows, err := q.ListAllBuilds(ctx)
	if err != nil {
		return nil, fmt.Errorf("list builds: %w", err)
	}
	return withAttributes(ctx, q, rows...)
}

// Put makes the stored builds equal to list, which comes from another computer. Builds that are not in list stay as they are.
// q must belong to a transaction, and the caller records why the builds changed.
func Put(ctx context.Context, q *db.Queries, list []Build) error {
	ids := make([]pgtype.UUID, len(list))
	for i, b := range list {
		ids[i] = b.ID
	}
	if err := q.ParkBuilds(ctx, ids); err != nil {
		return fmt.Errorf("park builds: %w", err)
	}
	for _, b := range list {
		if err := q.DeleteBuildAttributes(ctx, b.ID); err != nil {
			return fmt.Errorf("delete build attributes: %w", err)
		}
		if err := put(ctx, q, b); err != nil {
			return fmt.Errorf("build %s: %w", b.Nickname, err)
		}
	}
	return nil
}

func put(ctx context.Context, q *db.Queries, b Build) error {
	if _, err := q.ImportBuild(ctx, db.ImportBuildParams{ID: b.ID, PlayerID: b.PlayerID, Edition: b.Edition, Nickname: b.Nickname,
		Position: b.Position, HeightIn: b.HeightIn, WeightLb: b.WeightLb, WingspanIn: b.WingspanIn, Overall: b.Overall,
		IngestionID: b.IngestionID, ArchivedAt: b.ArchivedAt, CreatedAt: b.CreatedAt, UpdatedAt: b.UpdatedAt}); err != nil {
		return saveError(err)
	}
	return insertAttributes(ctx, q, b.ID, b)
}
