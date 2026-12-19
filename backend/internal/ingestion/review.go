package ingestion

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/builds"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/games"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/vision"
)

// The states of an ingestion.
const (
	extracting = "extracting"
	failed     = "extraction_failed"
	reviewing  = "needs_review"
	confirmed  = "confirmed"
	discarded  = "discarded"
	open       = "open" // only for lists: waiting for the reader or a person
)

// BuildDraft is the copy of an extracted build that a person corrects. It may be incomplete or wrong.
type BuildDraft struct {
	PlayerID   pgtype.UUID       `json:"player_id"`
	Nickname   *string           `json:"nickname"`
	Position   *string           `json:"position"`
	HeightIn   *int32            `json:"height_in"`
	WeightLb   *int32            `json:"weight_lb"`
	WingspanIn *int32            `json:"wingspan_in"`
	Overall    *int32            `json:"overall"`
	Attributes map[string]*int32 `json:"attributes"`
}

// DraftUpdate replaces the draft. Revision is the one the person was looking at.
type DraftUpdate struct {
	Revision *int32          `json:"revision"`
	Draft    json.RawMessage `json:"draft"` // a BuildDraft or a games.Input
}

// Confirmation turns the draft into a build or game. Warnings are named as field:code.
type Confirmation struct {
	Revision             *int32   `json:"revision"`
	AcknowledgedWarnings []string `json:"acknowledged_warnings"`
}

// draftOf copies what was read. The game's own build name is only a suggested nickname, and nobody is chosen as player.
func draftOf(p vision.BuildPayload) BuildDraft {
	d := BuildDraft{Nickname: p.Name.Value, Position: p.Position.Value, HeightIn: toInt32(p.HeightIn.Value),
		WeightLb: toInt32(p.WeightLb.Value), WingspanIn: toInt32(p.WingspanIn.Value), Overall: toInt32(p.Overall.Value),
		Attributes: map[string]*int32{}}
	for key, f := range p.Attributes {
		d.Attributes[key] = toInt32(f.Value)
	}
	return d
}

func (d BuildDraft) details() builds.Details {
	return builds.Details{
		Nickname:   builds.Optional[string]{Set: true, Value: d.Nickname},
		Position:   builds.Optional[string]{Set: true, Value: d.Position},
		HeightIn:   builds.Optional[int32]{Set: true, Value: d.HeightIn},
		WeightLb:   builds.Optional[int32]{Set: true, Value: d.WeightLb},
		WingspanIn: builds.Optional[int32]{Set: true, Value: d.WingspanIn},
		Overall:    builds.Optional[int32]{Set: true, Value: d.Overall},
		Attributes: builds.Optional[map[string]*int32]{Set: true, Value: &d.Attributes},
	}
}

// review fills in the saved draft, or a first one from what was read, with its findings. Without either it does nothing.
func review(ctx context.Context, q *db.Queries, ing db.Ingestion, payload []byte, out *Ingestion) error {
	if payload == nil && ing.Draft == nil {
		return nil
	}
	if ing.Kind == string(vision.Game) {
		return reviewGame(ctx, q, ing, payload, out.GameID, out)
	}
	var p vision.BuildPayload
	var err error
	if payload != nil {
		if p, err = vision.Decode[vision.BuildPayload](payload); err != nil {
			return fmt.Errorf("read payload: %w", err)
		}
	}
	d := draftOf(p)
	if ing.Draft != nil {
		d = BuildDraft{}
		if err := json.Unmarshal(ing.Draft, &d); err != nil {
			return fmt.Errorf("read draft: %w", err)
		}
	}
	defs, err := q.ListAttributeDefinitions(ctx, []string{ing.Edition})
	if err != nil {
		return fmt.Errorf("list attribute definitions: %w", err)
	}
	findings := buildFindings(d, p.Conflicts, defs)
	if d.PlayerID.Valid {
		if _, err := q.GetPlayer(ctx, d.PlayerID); errors.Is(err, pgx.ErrNoRows) {
			unknown := fault.Block("player_id", "unknown_player", "No such player")
			findings = slices.Insert(findings, 0, unknown)
		} else if err != nil {
			return fmt.Errorf("read player: %w", err)
		}
	}
	out.Draft, out.Findings = &d, findings
	return nil
}

// SaveDraft stores corrections, complete or not. After a failed extraction it starts the review by hand.
func (s *Service) SaveDraft(ctx context.Context, squadID, id pgtype.UUID, in DraftUpdate) (Ingestion, error) {
	if bytes.Contains(in.Draft, []byte(`\u0000`)) { // PostgreSQL cannot hold it
		return Ingestion{}, fault.Invalid(fault.Field{Field: "draft", Code: "invalid_character", Message: "Contains an invalid character"})
	}
	var out Ingestion
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		ing, err := lock(ctx, q, squadID, id)
		if err != nil {
			return err
		}
		if err := ready(ing, reviewing, failed); err != nil {
			return err
		}
		if err := current(ing, in.Revision); err != nil {
			return err
		}
		draft, err := cleanDraft(ing.Kind, in.Draft)
		if err != nil {
			return err
		}
		if err := q.SaveDraft(ctx, db.SaveDraftParams{ID: id, Draft: draft}); err != nil {
			return fmt.Errorf("save draft: %w", err)
		}
		out, err = load(ctx, q, squadID, id)
		return err
	})
	return out, err
}

// cleanDraft refuses fields that a draft of this kind does not have.
func cleanDraft(kind string, draft json.RawMessage) ([]byte, error) {
	var v any = &BuildDraft{}
	if kind == string(vision.Game) {
		v = &games.Input{}
	}
	dec := json.NewDecoder(bytes.NewReader(draft))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil || bytes.Equal(bytes.TrimSpace(draft), []byte("null")) {
		bad := fault.New(fault.Malformed, "The draft does not have the expected shape")
		bad.Fields = []fault.Field{{Field: "draft", Code: "malformed", Message: "Has a field or value that is not accepted"}}
		return nil, bad
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("encode draft: %w", err)
	}
	return b, nil
}

// Confirm creates the builds.Build or games.Game from the draft. Confirming again returns the same one.
func (s *Service) Confirm(ctx context.Context, squadID, id pgtype.UUID, in Confirmation) (any, error) {
	var out any
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		ing, err := lock(ctx, q, squadID, id)
		if err != nil {
			return err
		}
		isGame := ing.Kind == string(vision.Game)
		if ing.Status == confirmed {
			if isGame {
				out, err = games.FromIngestion(ctx, q, squadID, id)
			} else {
				out, err = builds.FromIngestion(ctx, q, id)
			}
			return err
		}
		if err := ready(ing, reviewing); err != nil {
			return err
		}
		if err := current(ing, in.Revision); err != nil {
			return err
		}
		now, err := load(ctx, q, squadID, id)
		if err != nil {
			return err
		}
		if slices.ContainsFunc(now.Duplicates, func(d games.Duplicate) bool { return d.Exact }) {
			return fault.New(fault.DuplicateGame, "This game was already recorded")
		}
		if err := fault.Refuse(now.Findings, in.AcknowledgedWarnings); err != nil {
			return err
		}
		switch draft := now.Draft.(type) {
		case *BuildDraft:
			out, err = builds.CreateFrom(ctx, q, draft.PlayerID, builds.NewBuild{Edition: ing.Edition, Details: draft.details()}, id)
		case *games.Input:
			out, err = games.Create(ctx, q, squadID, id, ing.Edition, *draft)
		default:
			err = fault.New(fault.InvalidState, "There is nothing to confirm")
		}
		if err != nil {
			return err
		}
		return end(ctx, q, id, confirmed)
	})
	return out, err
}

// Retry asks for another reading.
type Retry struct {
	ReplaceDraft bool `json:"replace_draft"` // gives up the saved draft for what will be read
}

// Extract reads the screenshots again. A saved draft is kept unless the person gives it up.
func (s *Service) Extract(ctx context.Context, squadID, id pgtype.UUID, in Retry) (Ingestion, error) {
	var out Ingestion
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		ing, err := lock(ctx, q, squadID, id)
		if err != nil {
			return err
		}
		if err := ready(ing, reviewing, failed); err != nil {
			return err
		}
		last, err := q.GetLatestExtraction(ctx, id)
		if err != nil {
			return fmt.Errorf("read extraction: %w", err)
		}
		if err := q.ExtractAgain(ctx, db.ExtractAgainParams{ID: id, DropDraft: in.ReplaceDraft}); err != nil {
			return fmt.Errorf("update ingestion: %w", err)
		}
		if _, err := q.InsertExtraction(ctx, db.InsertExtractionParams{IngestionID: id, Attempt: last.Attempt + 1}); err != nil {
			return fmt.Errorf("queue extraction: %w", err)
		}
		out, err = load(ctx, q, squadID, id)
		return err
	})
	return out, err
}

// Discard abandons an ingestion and keeps its screenshots. Discarding again changes nothing.
func (s *Service) Discard(ctx context.Context, squadID, id pgtype.UUID) (Ingestion, error) {
	var out Ingestion
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		ing, err := lock(ctx, q, squadID, id)
		if err != nil {
			return err
		}
		if ing.Status != discarded {
			if err := ready(ing, reviewing, failed); err != nil {
				return err
			}
			if err := end(ctx, q, id, discarded); err != nil {
				return err
			}
		}
		out, err = load(ctx, q, squadID, id)
		return err
	})
	return out, err
}

func lock(ctx context.Context, q *db.Queries, squadID, id pgtype.UUID) (db.Ingestion, error) {
	ing, err := q.LockSquadIngestion(ctx, db.LockSquadIngestionParams{SquadID: squadID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return ing, fault.New(fault.NotFound, "No such ingestion")
	} else if err != nil {
		return ing, fmt.Errorf("lock ingestion: %w", err)
	}
	return ing, nil
}

func end(ctx context.Context, q *db.Queries, id pgtype.UUID, status string) error {
	if err := q.EndReview(ctx, db.EndReviewParams{ID: id, Status: status}); err != nil {
		return fmt.Errorf("update ingestion: %w", err)
	}
	return nil
}

func ready(ing db.Ingestion, allowed ...string) error {
	if slices.Contains(allowed, ing.Status) {
		return nil
	}
	message := map[string]string{
		extracting: "The screenshots are still being read",
		failed:     "The screenshots could not be read. Enter the values first",
		confirmed:  "This was already confirmed",
		discarded:  "This was discarded",
	}[ing.Status]
	return fault.New(fault.InvalidState, message)
}

func current(ing db.Ingestion, revision *int32) error {
	if revision == nil {
		return fault.Invalid(fault.Field{Field: "revision", Code: "required", Message: "Required"})
	}
	if *revision != ing.Revision {
		return fault.New(fault.RevisionConflict, "Someone saved a newer draft. Reload it first")
	}
	return nil
}
