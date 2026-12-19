// Package ingestion turns uploaded screenshots into drafts for a person to check.
package ingestion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/db"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/uploads"
	"github.com/stevenkong24/nba2k-squad-analytics/backend/internal/vision"
)

// maxAttempts is how often one request to read screenshots is tried. A person asking again starts a new round.
const maxAttempts = 3

var errInterrupted = fmt.Errorf("%w: the program stopped while reading", vision.ErrTemporary)

// Worker reads queued screenshots, one ingestion at a time. Several workers can share a database.
type Worker struct {
	pool      *pgxpool.Pool
	store     *uploads.Store
	extractor vision.Extractor

	poll       time.Duration // how often an idle worker looks for work
	timeout    time.Duration // for one attempt
	lease      time.Duration // how long an attempt is reserved; longer than timeout
	retryDelay time.Duration // multiplied by the attempt number
}

// NewWorker returns a worker with the limits from docs/screenshot-ingestion.md.
func NewWorker(pool *pgxpool.Pool, store *uploads.Store, extractor vision.Extractor) *Worker {
	return &Worker{pool: pool, store: store, extractor: extractor,
		poll: time.Second, timeout: time.Minute, lease: 90 * time.Second, retryDelay: 10 * time.Second}
}

// Run works until ctx ends. An attempt that is cut short goes back to the queue.
func (w *Worker) Run(ctx context.Context) {
	for ctx.Err() == nil {
		busy, err := w.step(ctx)
		if err != nil && ctx.Err() == nil {
			slog.ErrorContext(ctx, "extraction worker", "error", err)
		}
		if busy && err == nil {
			continue
		}
		select {
		case <-ctx.Done():
		case <-time.After(w.poll):
		}
	}
}

// step does at most one job and reports whether there was one.
func (w *Worker) step(ctx context.Context) (bool, error) {
	if err := w.failExpired(ctx); err != nil {
		return false, err
	}
	q := db.New(w.pool)
	job, err := q.ClaimExtraction(ctx, w.lease.Seconds())
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	} else if err != nil {
		return false, fmt.Errorf("claim extraction: %w", err)
	}

	// No transaction is open while the screenshots are read.
	res, err := w.extract(ctx, q, job)
	if ctx.Err() != nil {
		release, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := q.ReleaseExtraction(release, db.ReleaseExtractionParams{ID: job.ID, LockedUntil: job.LockedUntil}); err != nil {
			return true, fmt.Errorf("release extraction: %w", err)
		}
		return true, nil
	}
	return true, pgx.BeginFunc(ctx, w.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		_, lockErr := q.LockLeasedExtraction(ctx, db.LockLeasedExtractionParams{ID: job.ID, LockedUntil: job.LockedUntil})
		if errors.Is(lockErr, pgx.ErrNoRows) {
			slog.WarnContext(ctx, "discarded a late extraction", "extraction_id", job.ID)
			return nil
		} else if lockErr != nil {
			return fmt.Errorf("lock extraction: %w", lockErr)
		}
		return w.finish(ctx, q, job, res, err)
	})
}

// failExpired ends one attempt whose worker disappeared, which queues the next attempt.
func (w *Worker) failExpired(ctx context.Context) error {
	return pgx.BeginFunc(ctx, w.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		job, err := q.LockExpiredExtraction(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		} else if err != nil {
			return fmt.Errorf("find expired extraction: %w", err)
		}
		return w.finish(ctx, q, job, vision.Response{}, errInterrupted)
	})
}

func (w *Worker) extract(ctx context.Context, q *db.Queries, job db.Extraction) (res vision.Response, err error) {
	ctx, cancel := context.WithTimeout(ctx, w.timeout)
	defer cancel()
	// One strange image must not stop the whole program.
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("the reader crashed: %v", p)
		}
	}()
	ing, err := q.GetIngestion(ctx, job.IngestionID)
	if err != nil {
		return res, fmt.Errorf("%w: read ingestion: %w", vision.ErrTemporary, err)
	}
	req := vision.Request{Kind: vision.Kind(ing.Kind)}
	defs, err := q.ListAttributeDefinitions(ctx, []string{ing.Edition})
	if err != nil {
		return res, fmt.Errorf("%w: read attributes: %w", vision.ErrTemporary, err)
	}
	for _, d := range defs {
		req.AttributeKeys = append(req.AttributeKeys, d.Key)
	}
	ids, err := q.ListIngestionUploads(ctx, ing.ID)
	if err != nil {
		return res, fmt.Errorf("%w: list images: %w", vision.ErrTemporary, err)
	}
	for _, id := range ids {
		u, f, err := w.store.Open(ctx, ing.SquadID, id)
		if err != nil {
			return res, fmt.Errorf("open image: %w", err)
		}
		data, err := io.ReadAll(f)
		_ = f.Close()
		if err != nil {
			return res, fmt.Errorf("read image: %w", err)
		}
		req.Images = append(req.Images, vision.Image{MIMEType: u.MimeType, Data: data})
	}
	if res, err = w.extractor.Extract(ctx, req); err != nil {
		return res, err
	}
	return res, vision.Check(req.Kind, res.Payload)
}

// finish records how an attempt ended, then queues another attempt or moves the ingestion on.
func (w *Worker) finish(ctx context.Context, q *db.Queries, job db.Extraction, res vision.Response, failure error) error {
	p := db.FinishExtractionParams{ID: job.ID, Status: "succeeded", Provider: optional(res.Provider), Model: optional(res.Model),
		PromptVersion: optional(res.PromptVersion), RawResponse: rawJSON(res.Raw), Payload: res.Payload}
	if failure != nil {
		message := failure.Error()
		p.Status, p.Payload, p.Error = "failed", nil, &message
	}
	if err := q.FinishExtraction(ctx, p); err != nil {
		return fmt.Errorf("finish extraction: %w", err)
	}

	status := "needs_review"
	if failure != nil {
		status = "extraction_failed"
		ing, err := q.GetIngestion(ctx, job.IngestionID)
		if err != nil {
			return fmt.Errorf("read ingestion: %w", err)
		}
		if vision.IsTemporary(failure) && job.Attempt%maxAttempts != 0 && ing.Status == "extracting" {
			if _, err := q.InsertExtraction(ctx, db.InsertExtractionParams{IngestionID: job.IngestionID, Attempt: job.Attempt + 1,
				DelaySeconds: w.retryDelay.Seconds() * float64(job.Attempt%maxAttempts)}); err != nil {
				return fmt.Errorf("queue another attempt: %w", err)
			}
			return nil
		}
	}
	if err := q.EndExtracting(ctx, db.EndExtractingParams{ID: job.IngestionID, Status: status}); err != nil {
		return fmt.Errorf("update ingestion: %w", err)
	}
	return nil
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// rawJSON keeps output that is not JSON as a JSON string, because the column holds JSON.
func rawJSON(raw []byte) []byte {
	if len(raw) == 0 {
		return nil
	}
	if json.Valid(raw) {
		return raw
	}
	b, _ := json.Marshal(string(raw)) // a string always encodes
	return b
}
