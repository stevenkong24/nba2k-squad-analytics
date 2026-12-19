// Package audit records what changed, when and why.
package audit

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
)

// Entry describes one change. Before is nil for a creation; SquadID is unset for data no squad owns.
type Entry struct {
	SquadID    pgtype.UUID
	EntityType string
	EntityID   pgtype.UUID
	Action     string
	Before     any
	After      any
	Reason     *string
}

// Record writes the entry through q, which must belong to the transaction that makes the change.
func Record(ctx context.Context, q *db.Queries, e Entry) error {
	before, err := encode(e.Before)
	if err != nil {
		return err
	}
	after, err := encode(e.After)
	if err != nil {
		return err
	}
	if err := q.InsertAuditEntry(ctx, db.InsertAuditEntryParams{
		SquadID: e.SquadID, EntityType: e.EntityType, EntityID: e.EntityID, Action: e.Action,
		Before: before, After: after, Reason: e.Reason,
	}); err != nil {
		return fmt.Errorf("record audit entry: %w", err)
	}
	return nil
}

// encode keeps a missing value as SQL NULL instead of JSON null.
func encode(v any) ([]byte, error) {
	if v == nil {
		return nil, nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("encode audit value: %w", err)
	}
	return b, nil
}
