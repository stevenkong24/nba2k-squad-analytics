package ingestion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/fault"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/games"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/uploads"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/vision"
)

// MaxImages is how many screenshots one ingestion can have.
const MaxImages = 4

// Ingestion is one attempt to import one build or game from screenshots. Nothing in it has been verified.
type Ingestion struct {
	ID          pgtype.UUID       `json:"id"`
	SquadID     pgtype.UUID       `json:"squad_id"`
	Edition     string            `json:"edition"`
	Kind        string            `json:"kind"`
	Status      string            `json:"status"`
	Revision    int32             `json:"revision"`
	UploadIDs   []pgtype.UUID     `json:"upload_ids"` // in the order sent
	Extraction  Extraction        `json:"extraction"`
	Draft       any               `json:"draft"`       // a *BuildDraft or *games.Input; nil until something was read or typed
	Findings    []fault.Finding   `json:"findings"`    // on the draft; nil without one
	Suggestions []Suggestion      `json:"suggestions"` // one for each participant of a game
	Changes     []games.Change    `json:"changes"`     // values of a game that differ from what was read
	Unsure      []string          `json:"unsure"`      // values of a game that were read with low confidence and are unchanged
	Duplicates  []games.Duplicate `json:"duplicates"`
	BuildID     pgtype.UUID       `json:"build_id"` // what confirming created
	GameID      pgtype.UUID       `json:"game_id"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	Repeated    bool              `json:"repeated,omitempty"` // Create found an earlier ingestion with one of the images
}

// Summary is an ingestion in a list.
type Summary struct {
	ID        pgtype.UUID   `json:"id"`
	Kind      string        `json:"kind"`
	Status    string        `json:"status"`
	UploadIDs []pgtype.UUID `json:"upload_ids"`
	BuildID   pgtype.UUID   `json:"build_id"`
	GameID    pgtype.UUID   `json:"game_id"`
	CreatedAt time.Time     `json:"created_at"`
}

// Extraction is the latest attempt to read the screenshots.
type Extraction struct {
	ID         pgtype.UUID     `json:"id"`
	Attempt    int16           `json:"attempt"`
	Status     string          `json:"status"`
	Provider   *string         `json:"provider"`
	Model      *string         `json:"model"`
	Payload    json.RawMessage `json:"payload"`
	Error      *string         `json:"error"`
	CreatedAt  time.Time       `json:"created_at"`
	FinishedAt *time.Time      `json:"finished_at"`
}

// File is an image as it was sent.
type File struct {
	Name string
	Data io.Reader
}

// Service takes ingestions from upload to confirmation.
type Service struct {
	pool  *pgxpool.Pool
	store *uploads.Store
}

// NewService returns an ingestion service.
func NewService(pool *pgxpool.Pool, store *uploads.Store) *Service { return &Service{pool, store} }

var errRepeated = errors.New("an image was sent before")

// Create stores the images and queues them for the worker. One unusable image refuses them all. When an image already
// belongs to an ingestion that was not discarded, that one is returned and nothing is stored.
func (s *Service) Create(ctx context.Context, squadID pgtype.UUID, kind, edition string, files []File) (Ingestion, error) {
	var out Ingestion
	var earlier pgtype.UUID
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		// One upload at a time for each squad, so the same image sent twice at once is noticed.
		if _, err := q.LockSquad(ctx, squadID); errors.Is(err, pgx.ErrNoRows) {
			return fault.New(fault.NotFound, "No such squad")
		} else if err != nil {
			return fmt.Errorf("read squad: %w", err)
		}
		defs, err := q.ListAttributeDefinitions(ctx, []string{edition})
		if err != nil {
			return fmt.Errorf("list attribute definitions: %w", err)
		}
		var bad []fault.Field
		if kind != string(vision.Build) && kind != string(vision.Game) {
			bad = append(bad, fault.Field{Field: "kind", Code: "unknown_kind", Message: "Must be build or game"})
		}
		if len(defs) == 0 {
			bad = append(bad, fault.Field{Field: "edition", Code: "unknown_edition", Message: "No such edition"})
		}
		if len(files) == 0 || len(files) > MaxImages {
			bad = append(bad, fault.Field{Field: "images", Code: "wrong_count", Message: fmt.Sprintf("Send from 1 to %d images", MaxImages)})
		}
		if bad != nil {
			return fault.Invalid(bad...)
		}

		var ids []pgtype.UUID
		for i, f := range files {
			u, err := s.store.Save(ctx, q, squadID, f.Name, f.Data)
			var refused *fault.Error
			if errors.As(err, &refused) {
				named := *refused
				named.Fields = []fault.Field{{Field: fmt.Sprintf("images[%d]", i), Code: string(refused.Kind), Message: f.Name + ": " + refused.Message}}
				return &named
			} else if err != nil {
				return err
			}
			if !slices.Contains(ids, u.ID) {
				ids = append(ids, u.ID)
			}
		}
		earlier, err = q.FindIngestionByUploads(ctx, db.FindIngestionByUploadsParams{SquadID: squadID, Kind: kind, UploadIds: ids})
		if err == nil {
			return errRepeated
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("find earlier ingestion: %w", err)
		}

		ing, err := q.InsertIngestion(ctx, db.InsertIngestionParams{SquadID: squadID, Edition: edition, Kind: kind})
		if err != nil {
			return fmt.Errorf("insert ingestion: %w", err)
		}
		for i, id := range ids {
			if err := q.InsertIngestionUpload(ctx, db.InsertIngestionUploadParams{IngestionID: ing.ID, UploadID: id,
				SquadID: squadID, Ordinal: int16(i + 1)}); err != nil {
				return fmt.Errorf("attach upload: %w", err)
			}
		}
		if _, err := q.InsertExtraction(ctx, db.InsertExtractionParams{IngestionID: ing.ID, Attempt: 1}); err != nil {
			return fmt.Errorf("queue extraction: %w", err)
		}
		out, err = load(ctx, q, squadID, ing.ID)
		return err
	})
	if errors.Is(err, errRepeated) {
		out, err = s.Get(ctx, squadID, earlier)
		out.Repeated = true
	}
	return out, err
}

// List returns one page of a squad's ingestions, newest first, and how many there are. An empty status or kind means
// any, and the status open means neither confirmed nor discarded.
func (s *Service) List(ctx context.Context, squadID pgtype.UUID, status, kind string, limit, offset int32) ([]Summary, int64, error) {
	q := db.New(s.pool)
	if _, err := q.GetSquad(ctx, squadID); errors.Is(err, pgx.ErrNoRows) {
		return nil, 0, fault.New(fault.NotFound, "No such squad")
	} else if err != nil {
		return nil, 0, fmt.Errorf("read squad: %w", err)
	}
	if status != "" && !slices.Contains([]string{open, extracting, failed, reviewing, confirmed, discarded}, status) {
		return nil, 0, fault.Invalid(fault.Field{Field: "status", Code: "unknown_status", Message: "No such status"})
	}
	total, err := q.CountSquadIngestions(ctx, db.CountSquadIngestionsParams{SquadID: squadID, Status: status, Kind: kind})
	if err != nil {
		return nil, 0, fmt.Errorf("count ingestions: %w", err)
	}
	rows, err := q.ListSquadIngestions(ctx, db.ListSquadIngestionsParams{SquadID: squadID, Status: status, Kind: kind, RowLimit: limit, RowOffset: offset})
	if err != nil {
		return nil, 0, fmt.Errorf("list ingestions: %w", err)
	}
	out := make([]Summary, len(rows))
	for i, r := range rows {
		out[i] = Summary{r.ID, r.Kind, r.Status, r.UploadIds, r.BuildID, r.GameID, r.CreatedAt}
	}
	return out, total, nil
}

// Get returns a squad's ingestion with its latest extraction, draft and findings.
func (s *Service) Get(ctx context.Context, squadID, id pgtype.UUID) (Ingestion, error) {
	return load(ctx, db.New(s.pool), squadID, id)
}

func load(ctx context.Context, q *db.Queries, squadID, id pgtype.UUID) (Ingestion, error) {
	row, err := q.GetSquadIngestion(ctx, db.GetSquadIngestionParams{SquadID: squadID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return Ingestion{}, fault.New(fault.NotFound, "No such ingestion")
	} else if err != nil {
		return Ingestion{}, fmt.Errorf("read ingestion: %w", err)
	}
	ing := row.Ingestion
	ids, err := q.ListIngestionUploads(ctx, id)
	if err != nil {
		return Ingestion{}, fmt.Errorf("list images: %w", err)
	}
	x, err := q.GetLatestExtraction(ctx, id)
	if err != nil {
		return Ingestion{}, fmt.Errorf("read extraction: %w", err)
	}
	out := Ingestion{ID: ing.ID, SquadID: ing.SquadID, Edition: ing.Edition, Kind: ing.Kind, Status: ing.Status, Revision: ing.Revision,
		UploadIDs: ids, BuildID: row.BuildID, GameID: row.GameID, CreatedAt: ing.CreatedAt, UpdatedAt: ing.UpdatedAt,
		Extraction: Extraction{x.ID, x.Attempt, x.Status, x.Provider, x.Model, x.Payload, x.Error, x.CreatedAt, x.FinishedAt}}
	err = review(ctx, q, ing, x.Payload, &out)
	return out, err
}
