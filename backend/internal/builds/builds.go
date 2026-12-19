// Package builds owns players' builds and their attribute ratings.
package builds

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/audit"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
)

const maxNicknameLength = 60

var positions = []string{"PG", "SG", "SF", "PF", "C"}

// Build is a character that one player owns. Nil numbers are unknown.
type Build struct {
	ID          pgtype.UUID       `json:"id"`
	PlayerID    pgtype.UUID       `json:"player_id"`
	Edition     string            `json:"edition"`
	Nickname    string            `json:"nickname"`
	Position    string            `json:"position"`
	HeightIn    *int16            `json:"height_in"`
	WeightLb    *int16            `json:"weight_lb"`
	WingspanIn  *int16            `json:"wingspan_in"`
	Overall     *int16            `json:"overall"`
	Attributes  map[string]*int16 `json:"attributes"`   // every attribute of the edition
	IngestionID pgtype.UUID       `json:"ingestion_id"` // null when entered by hand
	ArchivedAt  *time.Time        `json:"archived_at"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// Attribute describes one rating of an edition.
type Attribute struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Category string `json:"category"`
	Min      int16  `json:"min"`
	Max      int16  `json:"max"`
}

// Optional tells a field that was not sent from one that was sent as null.
type Optional[T any] struct {
	Set   bool
	Value *T
}

// UnmarshalJSON runs only when the field is present.
func (o *Optional[T]) UnmarshalJSON(b []byte) error {
	o.Set = true
	return json.Unmarshal(b, &o.Value)
}

// Details are the fields a person can edit. Attributes, when sent, replace all ratings; one left out becomes unknown.
type Details struct {
	Nickname   Optional[string]            `json:"nickname"`
	Position   Optional[string]            `json:"position"`
	HeightIn   Optional[int32]             `json:"height_in"`
	WeightLb   Optional[int32]             `json:"weight_lb"`
	WingspanIn Optional[int32]             `json:"wingspan_in"`
	Overall    Optional[int32]             `json:"overall"`
	Attributes Optional[map[string]*int32] `json:"attributes"`
}

// NewBuild is what creating a build needs.
type NewBuild struct {
	Edition string `json:"edition"`
	Details
}

// Changes holds the fields to update. A field that is not sent stays the same.
type Changes struct {
	Archived *bool `json:"archived"`
	Details
}

// Service manages builds.
type Service struct{ pool *pgxpool.Pool }

// NewService returns a build service.
func NewService(pool *pgxpool.Pool) *Service { return &Service{pool} }

// Attributes lists the ratings of an edition in the game's order.
func (s *Service) Attributes(ctx context.Context, edition string) ([]Attribute, error) {
	defs, err := definitions(ctx, db.New(s.pool), edition)
	if err != nil {
		return nil, err
	}
	if len(defs) == 0 {
		return nil, fault.New(fault.NotFound, "No such edition")
	}
	out := make([]Attribute, len(defs))
	for i, d := range defs {
		out[i] = Attribute{d.Key, d.Label, d.Category, d.MinValue, d.MaxValue}
	}
	return out, nil
}

// Create adds a build to a player.
func (s *Service) Create(ctx context.Context, playerID pgtype.UUID, in NewBuild) (Build, error) {
	var out Build
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) (err error) {
		out, err = CreateFrom(ctx, db.New(tx), playerID, in, pgtype.UUID{})
		return err
	})
	return out, err
}

// CreateFrom adds a build through q, which must belong to a transaction, and links it to its ingestion, if any.
func CreateFrom(ctx context.Context, q *db.Queries, playerID pgtype.UUID, in NewBuild, ingestionID pgtype.UUID) (Build, error) {
	return change(ctx, q, "created", func() (before *Build, id pgtype.UUID, err error) {
		if err := playerExists(ctx, q, playerID); err != nil {
			return nil, id, err
		}
		defs, err := definitions(ctx, q, in.Edition)
		if err != nil {
			return nil, id, err
		}
		if len(defs) == 0 {
			return nil, id, fault.Invalid(fault.Field{Field: "edition", Code: "unknown_edition", Message: "No such edition"})
		}
		b := Build{Edition: in.Edition}
		if bad := b.apply(in.Details, defs); bad != nil {
			return nil, id, fault.Invalid(bad...)
		}
		row, err := q.InsertBuild(ctx, db.InsertBuildParams{PlayerID: playerID, Edition: b.Edition, Nickname: b.Nickname,
			Position: b.Position, HeightIn: b.HeightIn, WeightLb: b.WeightLb, WingspanIn: b.WingspanIn, Overall: b.Overall, IngestionID: ingestionID})
		if err != nil {
			return nil, id, saveError(err)
		}
		return nil, row.ID, insertAttributes(ctx, q, row.ID, b)
	})
}

// Get returns one build, archived or not.
func (s *Service) Get(ctx context.Context, id pgtype.UUID) (Build, error) {
	q := db.New(s.pool)
	row, err := q.GetBuild(ctx, id)
	return one(ctx, q, row, err)
}

// List returns one page of a player's builds by nickname, and how many there are in total.
func (s *Service) List(ctx context.Context, playerID pgtype.UUID, includeArchived bool, limit, offset int32) ([]Build, int64, error) {
	q := db.New(s.pool)
	if err := playerExists(ctx, q, playerID); err != nil {
		return nil, 0, err
	}
	total, err := q.CountBuilds(ctx, db.CountBuildsParams{PlayerID: playerID, IncludeArchived: includeArchived})
	if err != nil {
		return nil, 0, fmt.Errorf("count builds: %w", err)
	}
	rows, err := q.ListBuilds(ctx, db.ListBuildsParams{PlayerID: playerID, IncludeArchived: includeArchived, RowLimit: limit, RowOffset: offset})
	if err != nil {
		return nil, 0, fmt.Errorf("list builds: %w", err)
	}
	out, err := withAttributes(ctx, q, rows...)
	return out, total, err
}

// Update edits a build, or archives or restores it. Its player and edition never change.
func (s *Service) Update(ctx context.Context, id pgtype.UUID, in Changes) (Build, error) {
	var out Build
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) (err error) {
		out, err = update(ctx, db.New(tx), id, in)
		return err
	})
	return out, err
}

func update(ctx context.Context, q *db.Queries, id pgtype.UUID, in Changes) (Build, error) {
	return change(ctx, q, "updated", func() (*Build, pgtype.UUID, error) {
		row, err := q.LockBuild(ctx, id)
		before, err := one(ctx, q, row, err)
		if err != nil {
			return nil, id, err
		}
		defs, err := definitions(ctx, q, before.Edition)
		if err != nil {
			return nil, id, err
		}
		b := before
		if bad := b.apply(in.Details, defs); bad != nil {
			return nil, id, fault.Invalid(bad...)
		}
		if in.Archived != nil && *in.Archived != (b.ArchivedAt != nil) {
			b.ArchivedAt = nil
			if *in.Archived {
				now := time.Now()
				b.ArchivedAt = &now
			}
		}
		if err := q.UpdateBuild(ctx, db.UpdateBuildParams{ID: id, Nickname: b.Nickname, Position: b.Position, HeightIn: b.HeightIn,
			WeightLb: b.WeightLb, WingspanIn: b.WingspanIn, Overall: b.Overall, ArchivedAt: b.ArchivedAt}); err != nil {
			return nil, id, saveError(err)
		}
		if !in.Attributes.Set {
			return &before, id, nil
		}
		if err := q.DeleteBuildAttributes(ctx, id); err != nil {
			return nil, id, fmt.Errorf("delete build attributes: %w", err)
		}
		return &before, id, insertAttributes(ctx, q, id, b)
	})
}

// apply copies the fields that were sent and reports every invalid value in the result.
func (b *Build) apply(d Details, defs []db.AttributeDefinition) (bad []fault.Field) {
	if d.Nickname.Set || b.Nickname == "" {
		b.Nickname = ""
		if d.Nickname.Value != nil {
			b.Nickname = strings.TrimSpace(*d.Nickname.Value)
		}
		bad = fault.CheckText(bad, "nickname", b.Nickname, maxNicknameLength)
	}
	if d.Position.Set || b.Position == "" {
		if d.Position.Value == nil || !slices.Contains(positions, *d.Position.Value) {
			bad = append(bad, fault.Field{Field: "position", Code: "unknown_position", Message: "Must be one of: " + strings.Join(positions, ", ")})
		} else {
			b.Position = *d.Position.Value
		}
	}
	number := func(field string, in *int32, dst **int16, lowest, highest int16) {
		*dst = nil
		if in == nil {
			return
		}
		if *in < int32(lowest) || *in > int32(highest) {
			bad = append(bad, fault.Field{Field: field, Code: "out_of_range", Message: fmt.Sprintf("Must be from %d to %d", lowest, highest)})
			return
		}
		v := int16(*in)
		*dst = &v
	}
	// Height, wingspan and weight limits only catch typing mistakes; they are not the game's limits.
	for _, f := range []struct {
		name            string
		in              Optional[int32]
		dst             **int16
		lowest, highest int16
	}{
		{"height_in", d.HeightIn, &b.HeightIn, 48, 108},
		{"weight_lb", d.WeightLb, &b.WeightLb, 80, 450},
		{"wingspan_in", d.WingspanIn, &b.WingspanIn, 48, 108},
		{"overall", d.Overall, &b.Overall, 0, 99},
	} {
		if f.in.Set {
			number(f.name, f.in.Value, f.dst, f.lowest, f.highest)
		}
	}
	if !d.Attributes.Set {
		return bad
	}
	sent := map[string]*int32{}
	if d.Attributes.Value != nil {
		sent = *d.Attributes.Value
	}
	b.Attributes = map[string]*int16{}
	for _, def := range defs {
		var v *int16
		number("attributes."+def.Key, sent[def.Key], &v, def.MinValue, def.MaxValue)
		b.Attributes[def.Key] = v
	}
	for _, key := range slices.Sorted(maps.Keys(sent)) {
		if _, known := b.Attributes[key]; !known {
			bad = append(bad, fault.Field{Field: "attributes." + key, Code: "unknown_attribute", Message: "This edition has no such attribute"})
		}
	}
	return bad
}

// Check reports what would stop a build with these details from being saved.
func Check(d Details, defs []db.AttributeDefinition) []fault.Field { return new(Build).apply(d, defs) }

// FromIngestion returns the build that an ingestion created.
func FromIngestion(ctx context.Context, q *db.Queries, ingestionID pgtype.UUID) (Build, error) {
	row, err := q.GetBuildByIngestion(ctx, ingestionID)
	return one(ctx, q, row, err)
}

// change runs fn, which works through q, then records the audit entry and returns the resulting build.
func change(ctx context.Context, q *db.Queries, action string, fn func() (before *Build, id pgtype.UUID, err error)) (Build, error) {
	before, id, err := fn()
	if err != nil {
		return Build{}, err
	}
	row, err := q.GetBuild(ctx, id)
	after, err := one(ctx, q, row, err)
	if err != nil {
		return Build{}, err
	}
	entry := audit.Entry{EntityType: "build", EntityID: id, Action: action, After: after}
	if before != nil {
		entry.Before = before
	}
	return after, audit.Record(ctx, q, entry)
}

func playerExists(ctx context.Context, q *db.Queries, id pgtype.UUID) error {
	if _, err := q.GetPlayer(ctx, id); errors.Is(err, pgx.ErrNoRows) {
		return fault.New(fault.NotFound, "No such player")
	} else if err != nil {
		return fmt.Errorf("read player: %w", err)
	}
	return nil
}

func one(ctx context.Context, q *db.Queries, row db.Build, err error) (Build, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return Build{}, fault.New(fault.NotFound, "No such build")
	} else if err != nil {
		return Build{}, fmt.Errorf("read build: %w", err)
	}
	out, err := withAttributes(ctx, q, row)
	if err != nil {
		return Build{}, err
	}
	return out[0], nil
}

func withAttributes(ctx context.Context, q *db.Queries, rows ...db.Build) ([]Build, error) {
	ids, editions := make([]pgtype.UUID, len(rows)), make([]string, len(rows))
	for i, r := range rows {
		ids[i], editions[i] = r.ID, r.Edition
	}
	defs, err := definitions(ctx, q, editions...)
	if err != nil {
		return nil, err
	}
	ratings, err := q.ListBuildAttributes(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list build attributes: %w", err)
	}
	byBuild := map[pgtype.UUID]map[string]*int16{}
	for _, r := range rows {
		byBuild[r.ID] = map[string]*int16{}
		for _, d := range defs {
			if d.Edition == r.Edition {
				byBuild[r.ID][d.Key] = nil
			}
		}
	}
	for _, a := range ratings {
		byBuild[a.BuildID][a.Key] = &a.Value
	}
	out := make([]Build, len(rows))
	for i, r := range rows {
		out[i] = Build{r.ID, r.PlayerID, r.Edition, r.Nickname, r.Position, r.HeightIn, r.WeightLb, r.WingspanIn, r.Overall,
			byBuild[r.ID], r.IngestionID, r.ArchivedAt, r.CreatedAt, r.UpdatedAt}
	}
	return out, nil
}

func definitions(ctx context.Context, q *db.Queries, editions ...string) ([]db.AttributeDefinition, error) {
	defs, err := q.ListAttributeDefinitions(ctx, editions)
	if err != nil {
		return nil, fmt.Errorf("list attribute definitions: %w", err)
	}
	return defs, nil
}

func insertAttributes(ctx context.Context, q *db.Queries, id pgtype.UUID, b Build) error {
	p := db.InsertBuildAttributesParams{BuildID: id, Edition: b.Edition}
	for key, value := range b.Attributes {
		if value != nil {
			p.Keys, p.Ratings = append(p.Keys, key), append(p.Ratings, *value)
		}
	}
	if err := q.InsertBuildAttributes(ctx, p); err != nil {
		return fmt.Errorf("insert build attributes: %w", err)
	}
	return nil
}

func saveError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.ConstraintName == "builds_active_nickname" {
		const message = "This player already has a build with this nickname"
		return &fault.Error{Kind: fault.NicknameTaken, Message: message,
			Fields: []fault.Field{{Field: "nickname", Code: "taken", Message: message}}}
	}
	return fmt.Errorf("save build: %w", err)
}
