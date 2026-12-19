package ingestion

import (
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/builds"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
)

func (e env) wantFault(what string, err error, kind fault.Kind, fields string) {
	e.t.Helper()
	var f *fault.Error
	if !errors.As(err, &f) || f.Kind != kind {
		e.t.Errorf("%s: want %s, got %v", what, kind, err)
		return
	}
	var names []string
	for _, x := range f.Fields {
		names = append(names, x.Field)
	}
	if got := strings.Join(names, ","); got != fields {
		e.t.Errorf("%s: want errors on %q, got %q", what, fields, got)
	}
}

func (e env) number(sql string, args ...any) (n int) {
	e.t.Helper()
	e.scan(&n, sql, args...)
	return n
}

// reviewed returns an ingestion that the fake reader finished with the given scenario.
func (e env) reviewed(svc *Service, scenario string) Ingestion {
	e.t.Helper()
	ing, err := svc.Create(e.t.Context(), e.squad, "build", "nba2k27", []File{picture(e.t, 1)})
	if err != nil {
		e.t.Fatal(err)
	}
	e.drain(e.fake(scenario))
	if ing, err = svc.Get(e.t.Context(), e.squad, ing.ID); err != nil {
		e.t.Fatal(err)
	}
	return ing
}

func (e env) player(name string) (id pgtype.UUID) {
	e.t.Helper()
	e.scan(&id, "INSERT INTO players (display_name) VALUES ($1) RETURNING id", name)
	return id
}

func raw(draft any) json.RawMessage {
	b, err := json.Marshal(draft)
	if err != nil {
		panic(err)
	}
	return b
}

func buildDraft(ing Ingestion) *BuildDraft {
	d, _ := ing.Draft.(*BuildDraft)
	return d
}

func rev(n int32) *int32 { return &n }

func TestConfirmBuild(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx, svc := t.Context(), NewService(e.pool, e.store)
	ing := e.reviewed(svc, "partial")
	if d := buildDraft(ing); d == nil || *d.Nickname != "Floor General" || *d.HeightIn != 75 || d.WeightLb != nil || d.PlayerID.Valid {
		t.Fatalf("first draft %+v", d)
	}
	var extraction string
	const read = "SELECT payload::text || raw_response::text FROM extractions WHERE ingestion_id = $1"
	e.scan(&extraction, read, ing.ID)

	_, err := svc.Confirm(ctx, e.squad, ing.ID, Confirmation{Revision: rev(0)})
	e.wantFault("no player", err, fault.Validation, "player_id")

	// Filling in one of three missing numbers leaves two warnings.
	draft, weight := *buildDraft(ing), int32(190)
	draft.PlayerID, draft.WeightLb = e.player("One"), &weight
	if ing, err = svc.SaveDraft(ctx, e.squad, ing.ID, DraftUpdate{rev(0), raw(draft)}); err != nil || ing.Revision != 1 || len(ing.Findings) != 2 {
		t.Fatalf("saved %+v, %v", ing, err)
	}
	_, err = svc.SaveDraft(ctx, e.squad, ing.ID, DraftUpdate{rev(0), raw(BuildDraft{})})
	e.wantFault("stale draft", err, fault.RevisionConflict, "")
	_, err = svc.SaveDraft(ctx, e.squad, ing.ID, DraftUpdate{nil, raw(BuildDraft{})})
	e.wantFault("no revision", err, fault.Validation, "revision")
	if ing, err = svc.Get(ctx, e.squad, ing.ID); err != nil || *buildDraft(ing).WeightLb != 190 || buildDraft(ing).PlayerID != draft.PlayerID {
		t.Errorf("the draft was lost: %+v, %v", ing.Draft, err)
	}

	_, err = svc.Confirm(ctx, e.squad, ing.ID, Confirmation{Revision: rev(0)})
	e.wantFault("stale confirm", err, fault.RevisionConflict, "")
	_, err = svc.Confirm(ctx, e.squad, ing.ID, Confirmation{Revision: rev(1), AcknowledgedWarnings: []string{"overall:missing"}})
	e.wantFault("unacknowledged", err, fault.Unacknowledged, "attributes.strength")
	if n := e.number("SELECT count(*) FROM builds"); n != 0 {
		t.Fatalf("%d builds exist before confirming", n)
	}

	// Several confirms at the same moment make one build.
	yes := Confirmation{Revision: rev(1), AcknowledgedWarnings: []string{"overall:missing", "attributes.strength:missing"}}
	ids := make([]pgtype.UUID, 4)
	var wg sync.WaitGroup
	for i := range ids {
		wg.Go(func() {
			v, err := svc.Confirm(ctx, e.squad, ing.ID, yes)
			if err != nil {
				t.Error(err)
				return
			}
			b := v.(builds.Build)
			ids[i] = b.ID
			if b.IngestionID != ing.ID || b.PlayerID != draft.PlayerID || *b.WeightLb != 190 || b.Overall != nil || b.Attributes["strength"] != nil || *b.Attributes["steal"] != 83 {
				t.Errorf("built %+v", b)
			}
		})
	}
	wg.Wait()
	for _, id := range ids {
		if id != ids[0] {
			t.Errorf("different builds: %v", ids)
		}
	}
	if n := e.number("SELECT count(*) FROM builds"); n != 1 {
		t.Errorf("%d builds", n)
	}
	if n := e.number("SELECT count(*) FROM audit_log WHERE entity_id = $1 AND action = 'created' AND after->>'ingestion_id' = $2", ids[0], ing.ID.String()); n != 1 {
		t.Errorf("%d audit entries", n)
	}
	var after string
	if e.scan(&after, read, ing.ID); after != extraction {
		t.Error("the extraction changed")
	}

	_, err = svc.SaveDraft(ctx, e.squad, ing.ID, DraftUpdate{rev(1), raw(draft)})
	e.wantFault("edit after confirm", err, fault.InvalidState, "")
	_, err = svc.Discard(ctx, e.squad, ing.ID)
	e.wantFault("discard after confirm", err, fault.InvalidState, "")
}

func TestFailedConfirmChangesNothing(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx, svc := t.Context(), NewService(e.pool, e.store)
	ing := e.reviewed(svc, "success")
	draft := *buildDraft(ing)

	// This draft can be saved, but not confirmed.
	short := int32(7)
	draft.HeightIn, draft.Nickname, draft.PlayerID = &short, nil, pgtype.UUID{Valid: true}
	if _, err := svc.SaveDraft(ctx, e.squad, ing.ID, DraftUpdate{rev(0), raw(draft)}); err != nil {
		t.Fatal(err)
	}
	_, err := svc.Confirm(ctx, e.squad, ing.ID, Confirmation{Revision: rev(1)})
	e.wantFault("invalid draft", err, fault.Validation, "player_id,nickname,height_in")

	// The player already has a build with this nickname, which only the database notices.
	draft = *buildDraft(ing)
	draft.PlayerID = e.player("One")
	e.exec("INSERT INTO builds (player_id, edition, nickname, position) VALUES ($1, 'nba2k27', 'floor general', 'PG')", draft.PlayerID)
	if _, err := svc.SaveDraft(ctx, e.squad, ing.ID, DraftUpdate{rev(1), raw(draft)}); err != nil {
		t.Fatal(err)
	}
	_, err = svc.Confirm(ctx, e.squad, ing.ID, Confirmation{Revision: rev(2)})
	e.wantFault("taken nickname", err, fault.NicknameTaken, "nickname")
	if n := e.number("SELECT (SELECT count(*) FROM builds) + (SELECT count(*) FROM audit_log)"); n != 1 {
		t.Errorf("a failed confirm left rows: %d", n)
	}
	e.want(ing.ID, "needs_review:succeeded")

	nul := "a\x00"
	draft.Nickname = &nul
	_, err = svc.SaveDraft(ctx, e.squad, ing.ID, DraftUpdate{rev(2), raw(draft)})
	e.wantFault("zero byte", err, fault.Validation, "draft")
}

func TestDiscardAndContinueByHand(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx, svc := t.Context(), NewService(e.pool, e.store)
	ing, err := svc.Create(ctx, e.squad, "build", "nba2k27", []File{picture(t, 1)})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.SaveDraft(ctx, e.squad, ing.ID, DraftUpdate{rev(0), raw(BuildDraft{})})
	e.wantFault("edit while reading", err, fault.InvalidState, "")
	_, err = svc.Confirm(ctx, e.squad, ing.ID, Confirmation{Revision: rev(0)})
	e.wantFault("confirm while reading", err, fault.InvalidState, "")
	_, err = svc.Discard(ctx, e.squad, ing.ID)
	e.wantFault("discard while reading", err, fault.InvalidState, "")

	e.drain(e.fake("refused"))
	if ing, err = svc.SaveDraft(ctx, e.squad, ing.ID, DraftUpdate{rev(0), raw(BuildDraft{})}); err != nil || ing.Status != "needs_review" {
		t.Errorf("continue by hand: %+v, %v", ing, err)
	}
	for range 2 {
		if ing, err = svc.Discard(ctx, e.squad, ing.ID); err != nil || ing.Status != "discarded" {
			t.Errorf("discard: %+v, %v", ing, err)
		}
	}
	_, err = svc.Confirm(ctx, e.squad, ing.ID, Confirmation{Revision: rev(1)})
	e.wantFault("confirm after discard", err, fault.InvalidState, "")

	var other pgtype.UUID
	e.scan(&other, "INSERT INTO squads (name) VALUES ('Other') RETURNING id")
	_, err = svc.Discard(ctx, other, ing.ID)
	e.wantFault("another squad", err, fault.NotFound, "")
}
