package audit

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/dbtest"
)

func TestAuditLog(t *testing.T) {
	t.Parallel()
	pool, ctx := dbtest.New(t), t.Context()
	id := pgtype.UUID{Bytes: [16]byte{1}, Valid: true}
	record := func(commit bool, actions ...string) {
		t.Helper()
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		for _, action := range actions {
			e := Entry{EntityType: "player", EntityID: id, Action: action, After: map[string]string{"name": action}}
			if err := Record(ctx, db.New(tx), e); err != nil {
				t.Fatal(err)
			}
		}
		if commit {
			if err := tx.Commit(ctx); err != nil {
				t.Fatal(err)
			}
		}
	}
	record(true, "first", "second")
	record(false, "rolled back")
	record(true, "third")

	entries, err := db.New(pool).ListAuditEntries(ctx, db.ListAuditEntriesParams{EntityType: "player", EntityID: id})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Action)
		if e.Before != nil || !strings.Contains(string(e.After), e.Action) {
			t.Errorf("before %s, after %s", e.Before, e.After)
		}
	}
	if strings.Join(got, ",") != "first,second,third" {
		t.Errorf("got %v", got)
	}

	for _, sql := range []string{"UPDATE audit_log SET reason = 'x'", "DELETE FROM audit_log", "TRUNCATE audit_log"} {
		if _, err := pool.Exec(ctx, sql); err == nil || !strings.Contains(err.Error(), "append-only") {
			t.Errorf("%s: got %v", sql, err)
		}
	}
}
