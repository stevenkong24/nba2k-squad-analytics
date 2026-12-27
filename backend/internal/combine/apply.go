package combine

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/audit"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/builds"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/games"
)

// apply writes what differs between ours, which the transaction has read, and the plan. Then it reads everything again, and
// any difference from the plan is an error that must cancel the transaction. It returns what is stored now.
func apply(ctx context.Context, tx pgx.Tx, ours State, plan Plan) (State, error) {
	q, want := db.New(tx), plan.Result
	for _, step := range []func(context.Context, *db.Queries, State, State) error{putPeople, putSquads, putImports, putRecords, putAudit} {
		if err := step(ctx, q, ours, want); err != nil {
			return State{}, fmt.Errorf("write the other computer's data: %w", err)
		}
	}
	for _, n := range plan.Notes {
		if err := audit.Record(ctx, q, audit.Entry{SquadID: n.Squad, EntityType: n.Type, EntityID: n.Entity, Action: n.Action,
			Before: n.Before, After: n.After, Reason: &n.Reason}); err != nil {
			return State{}, err
		}
	}
	stored, err := read(ctx, tx)
	if err != nil {
		return State{}, err
	}
	planned := index(want.Audit, auditKey)
	extra := 0
	for _, e := range stored.Audit {
		if p, ok := planned[auditKey(e)]; !ok {
			extra++
		} else if encode(p) != encode(e) {
			return State{}, fmt.Errorf("nothing was changed: audit entry %s would be stored differently", e.ID)
		}
	}
	if extra != len(plan.Notes) || len(stored.Audit) != len(planned)+extra {
		return State{}, errors.New("nothing was changed: the audit log would not be complete")
	}
	is, should := plain(stored), plain(want)
	is.Audit, should.Audit, should.Schema = nil, nil, is.Schema
	if encode(is) != encode(should) {
		detail := ""
		if d := games.Diff(games.Flatten(should), games.Flatten(is)); len(d) > 0 {
			detail = ", first in " + d[0].Field
		}
		return State{}, fmt.Errorf("nothing was changed: the data would be stored differently than planned%s", detail)
	}
	return stored, nil
}

// changed returns the records of want that ours lacks or has differently.
func changed[T any](ours, want []T, key func(T) string) (out []T) {
	have := index(ours, key)
	for _, v := range want {
		if old, ok := have[key(v)]; !ok || encode(old) != encode(v) {
			out = append(out, v)
		}
	}
	return out
}

func putPeople(ctx context.Context, q *db.Queries, ours, want State) error {
	list := changed(ours.Players, want.Players, playerKey)
	for _, p := range list {
		if err := q.PutPlayer(ctx, db.PutPlayerParams{ID: p.ID, DisplayName: p.DisplayName, Bio: p.Bio, ArchivedAt: p.ArchivedAt,
			CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt}); err != nil {
			return fmt.Errorf("player: %w", err)
		}
		if err := q.RetireCurrentGamertag(ctx, p.ID); err != nil {
			return fmt.Errorf("gamertag: %w", err)
		}
	}
	for _, g := range changed(ours.Gamertags, want.Gamertags, gamertagKey) {
		if err := q.PutGamertag(ctx, db.PutGamertagParams(g)); err != nil {
			return fmt.Errorf("gamertag: %w", err)
		}
	}
	for _, p := range list {
		if _, err := q.SetCurrentGamertag(ctx, db.SetCurrentGamertagParams{PlayerID: p.ID, Gamertag: p.Gamertag}); err != nil {
			return fmt.Errorf("gamertag: %w", err)
		}
	}
	return nil
}

func putSquads(ctx context.Context, q *db.Queries, ours, want State) error {
	for _, s := range changed(ours.Squads, want.Squads, squadKey) {
		if err := q.PutSquad(ctx, db.PutSquadParams(s)); err != nil {
			return fmt.Errorf("squad: %w", err)
		}
	}
	members := changed(ours.Memberships, want.Memberships, membershipKey)
	for _, active := range []bool{false, true} { // an end comes before the next beginning
		for _, m := range members {
			if (m.LeftAt == nil) != active {
				continue
			}
			known, err := q.SetMembershipEnd(ctx, db.SetMembershipEndParams(m))
			if err == nil && known == 0 {
				err = q.PutMembership(ctx, db.PutMembershipParams(m))
			}
			if err != nil {
				return fmt.Errorf("membership: %w", err)
			}
		}
	}
	goals := changed(ours.Goals, want.Goals, goalKey)
	ids := make([]pgtype.UUID, len(goals))
	for i, g := range goals {
		ids[i] = g.ID
	}
	if err := q.ParkGoals(ctx, ids); err != nil {
		return fmt.Errorf("goal: %w", err)
	}
	for _, g := range goals {
		if err := q.PutGoal(ctx, db.PutGoalParams{ID: g.ID, SquadID: g.SquadID, Metric: g.Metric, Direction: g.Direction, Target: g.Target,
			ArchivedAt: g.ArchivedAt, CreatedAt: g.CreatedAt, UpdatedAt: g.UpdatedAt}); err != nil {
			return fmt.Errorf("goal: %w", err)
		}
	}
	return nil
}

func putImports(ctx context.Context, q *db.Queries, ours, want State) error {
	for _, s := range changed(ours.Screenshots, want.Screenshots, screenshotKey) {
		if err := q.PutUpload(ctx, db.PutUploadParams{SquadID: s.SquadID, Sha256: s.SHA256, MimeType: s.MimeType, ByteSize: s.ByteSize,
			OriginalFilename: s.OriginalFilename, CreatedAt: s.CreatedAt}); err != nil {
			return fmt.Errorf("screenshot: %w", err)
		}
	}
	for _, e := range changed(ours.Imports, want.Imports, importKey) {
		if err := q.PutIngestion(ctx, db.PutIngestionParams{ID: e.ID, SquadID: e.SquadID, Edition: e.Edition, Kind: e.Kind, Draft: orNull(e.Draft),
			Revision: e.Revision, CreatedAt: e.CreatedAt, UpdatedAt: e.UpdatedAt}); err != nil {
			return fmt.Errorf("import: %w", err)
		}
		for i, hash := range e.Screenshots {
			if err := q.PutIngestionUpload(ctx, db.PutIngestionUploadParams{IngestionID: e.ID, Ordinal: int16(i + 1), SquadID: e.SquadID, Sha256: hash}); err != nil { //nolint:gosec // a few
				return fmt.Errorf("screenshot of an import: %w", err)
			}
		}
		if err := q.DeleteOpenExtractions(ctx, e.ID); err != nil {
			return fmt.Errorf("extraction: %w", err)
		}
		for _, r := range e.Readings {
			if err := q.PutExtraction(ctx, db.PutExtractionParams{ID: r.ID, IngestionID: e.ID, Attempt: r.Attempt, Status: r.Status, Provider: r.Provider,
				Model: r.Model, PromptVersion: r.PromptVersion, RawResponse: orNull(r.RawResponse), Payload: orNull(r.Payload), Error: r.Error,
				CreatedAt: r.CreatedAt, FinishedAt: r.FinishedAt}); err != nil {
				return fmt.Errorf("extraction: %w", err)
			}
		}
	}
	return nil
}

func putRecords(ctx context.Context, q *db.Queries, ours, want State) error {
	if err := builds.Put(ctx, q, changed(ours.Builds, want.Builds, buildKey)); err != nil {
		return err
	}
	return games.Put(ctx, q, changed(ours.Games, want.Games, gameKey))
}

func putAudit(ctx context.Context, q *db.Queries, ours, want State) error {
	for _, e := range changed(ours.Audit, want.Audit, auditKey) {
		if err := q.PutAuditEntry(ctx, db.PutAuditEntryParams{ID: e.ID, SquadID: e.SquadID, EntityType: e.EntityType, EntityID: e.EntityID,
			Action: e.Action, Before: orNull(e.Before), After: orNull(e.After), Reason: e.Reason, CreatedAt: e.CreatedAt}); err != nil {
			return fmt.Errorf("audit entry: %w", err)
		}
	}
	return nil
}

// orNull keeps a missing value as SQL NULL instead of JSON null.
func orNull(b []byte) []byte {
	if slices.Equal(b, []byte("null")) {
		return nil
	}
	return b
}
