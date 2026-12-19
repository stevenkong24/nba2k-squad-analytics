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
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/uploads"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/vision"
)

// MaxImages is how many screenshots one ingestion can have.
const MaxImages = 4

// Ingestion is one attempt to import one build from screenshots. Nothing in it has been verified.
type Ingestion struct {
	ID         pgtype.UUID   `json:"id"`
	SquadID    pgtype.UUID   `json:"squad_id"`
	Edition    string        `json:"edition"`
	Kind       string        `json:"kind"`
	Status     string        `json:"status"`
	Revision   int32         `json:"revision"`
	UploadIDs  []pgtype.UUID `json:"upload_ids"` // in the order sent
	Extraction Extraction    `json:"extraction"`
	Findings   []Finding     `json:"findings"` // nil until something was read
	CreatedAt  time.Time     `json:"created_at"`
	UpdatedAt  time.Time     `json:"updated_at"`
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

// Service creates and reads ingestions.
type Service struct {
	pool  *pgxpool.Pool
	store *uploads.Store
}

// NewService returns an ingestion service.
func NewService(pool *pgxpool.Pool, store *uploads.Store) *Service { return &Service{pool, store} }

// Create stores the images and queues them for the worker. One unusable image refuses them all.
func (s *Service) Create(ctx context.Context, squadID pgtype.UUID, kind, edition string, files []File) (Ingestion, error) {
	var out Ingestion
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if _, err := q.GetSquad(ctx, squadID); errors.Is(err, pgx.ErrNoRows) {
			return fault.New(fault.NotFound, "No such squad")
		} else if err != nil {
			return fmt.Errorf("read squad: %w", err)
		}
		defs, err := q.ListAttributeDefinitions(ctx, []string{edition})
		if err != nil {
			return fmt.Errorf("list attribute definitions: %w", err)
		}
		var bad []fault.Field
		if kind != string(vision.Build) {
			bad = append(bad, fault.Field{Field: "kind", Code: "unknown_kind", Message: "Must be build"})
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

		ing, err := q.InsertIngestion(ctx, db.InsertIngestionParams{SquadID: squadID, Edition: edition, Kind: kind})
		if err != nil {
			return fmt.Errorf("insert ingestion: %w", err)
		}
		var ids []pgtype.UUID
		for _, f := range files {
			u, err := s.store.Save(ctx, q, squadID, f.Name, f.Data)
			if err != nil {
				return err
			}
			if slices.Contains(ids, u.ID) {
				continue
			}
			ids = append(ids, u.ID)
			if err := q.InsertIngestionUpload(ctx, db.InsertIngestionUploadParams{IngestionID: ing.ID, UploadID: u.ID,
				SquadID: squadID, Ordinal: int16(len(ids))}); err != nil {
				return fmt.Errorf("attach upload: %w", err)
			}
		}
		if _, err := q.InsertExtraction(ctx, db.InsertExtractionParams{IngestionID: ing.ID, Attempt: 1}); err != nil {
			return fmt.Errorf("queue extraction: %w", err)
		}
		out, err = load(ctx, q, squadID, ing.ID)
		return err
	})
	return out, err
}

// Get returns a squad's ingestion with its latest extraction and the findings on it.
func (s *Service) Get(ctx context.Context, squadID, id pgtype.UUID) (Ingestion, error) {
	return load(ctx, db.New(s.pool), squadID, id)
}

func load(ctx context.Context, q *db.Queries, squadID, id pgtype.UUID) (Ingestion, error) {
	ing, err := q.GetSquadIngestion(ctx, db.GetSquadIngestionParams{SquadID: squadID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return Ingestion{}, fault.New(fault.NotFound, "No such ingestion")
	} else if err != nil {
		return Ingestion{}, fmt.Errorf("read ingestion: %w", err)
	}
	ids, err := q.ListIngestionUploads(ctx, id)
	if err != nil {
		return Ingestion{}, fmt.Errorf("list images: %w", err)
	}
	x, err := q.GetLatestExtraction(ctx, id)
	if err != nil {
		return Ingestion{}, fmt.Errorf("read extraction: %w", err)
	}
	out := Ingestion{ID: ing.ID, SquadID: ing.SquadID, Edition: ing.Edition, Kind: ing.Kind, Status: ing.Status, Revision: ing.Revision,
		UploadIDs: ids, CreatedAt: ing.CreatedAt, UpdatedAt: ing.UpdatedAt,
		Extraction: Extraction{x.ID, x.Attempt, x.Status, x.Provider, x.Model, x.Payload, x.Error, x.CreatedAt, x.FinishedAt}}
	if x.Payload == nil || ing.Kind != string(vision.Build) {
		return out, nil
	}
	p, err := vision.Decode[vision.BuildPayload](x.Payload)
	if err != nil {
		return Ingestion{}, fmt.Errorf("read payload: %w", err)
	}
	defs, err := q.ListAttributeDefinitions(ctx, []string{ing.Edition})
	if err != nil {
		return Ingestion{}, fmt.Errorf("list attribute definitions: %w", err)
	}
	out.Findings = buildFindings(p, defs)
	return out, nil
}
