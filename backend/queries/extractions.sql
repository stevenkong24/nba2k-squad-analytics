-- name: InsertExtraction :one
INSERT INTO extractions (ingestion_id, attempt, locked_until)
VALUES (sqlc.arg(ingestion_id), sqlc.arg(attempt), now() + make_interval(secs => sqlc.arg(delay_seconds)::float8)) RETURNING *;

-- name: ClaimExtraction :one
UPDATE extractions SET status = 'running', locked_until = clock_timestamp() + make_interval(secs => sqlc.arg(lease_seconds)::float8)
WHERE id = (
    SELECT e.id FROM extractions e WHERE e.status = 'queued' AND (e.locked_until IS NULL OR e.locked_until <= clock_timestamp())
    ORDER BY e.created_at, e.id LIMIT 1 FOR UPDATE SKIP LOCKED
) RETURNING *;

-- name: LockExpiredExtraction :one
SELECT * FROM extractions WHERE status = 'running' AND locked_until <= clock_timestamp()
ORDER BY locked_until LIMIT 1 FOR UPDATE SKIP LOCKED;

-- name: LockLeasedExtraction :one
SELECT * FROM extractions
WHERE id = $1 AND status = 'running' AND locked_until = $2 AND locked_until > clock_timestamp() FOR UPDATE;

-- name: FinishExtraction :exec
UPDATE extractions SET status = $2, provider = $3, model = $4, prompt_version = $5, raw_response = $6, payload = $7,
    error = $8, locked_until = NULL, finished_at = now() WHERE id = $1;

-- name: ReleaseExtraction :exec
UPDATE extractions SET status = 'queued', locked_until = NULL WHERE id = $1 AND status = 'running' AND locked_until = $2;

-- name: GetIngestion :one
SELECT * FROM ingestions WHERE id = $1;

-- name: EndExtracting :exec
UPDATE ingestions SET status = $2, updated_at = now() WHERE id = $1 AND status = 'extracting';

-- name: ListIngestionUploads :many
SELECT upload_id FROM ingestion_uploads WHERE ingestion_id = $1 ORDER BY ordinal;

-- name: InsertIngestion :one
INSERT INTO ingestions (squad_id, edition, kind) VALUES ($1, $2, $3) RETURNING *;

-- name: InsertIngestionUpload :exec
INSERT INTO ingestion_uploads (ingestion_id, upload_id, squad_id, ordinal) VALUES ($1, $2, $3, $4);

-- name: GetSquadIngestion :one
SELECT * FROM ingestions WHERE squad_id = $1 AND id = $2;

-- name: GetLatestExtraction :one
SELECT * FROM extractions WHERE ingestion_id = $1 ORDER BY attempt DESC LIMIT 1;

-- name: LockSquadIngestion :one
SELECT * FROM ingestions WHERE squad_id = $1 AND id = $2 FOR UPDATE;

-- name: SaveDraft :exec
UPDATE ingestions SET draft = $2, revision = revision + 1, status = 'needs_review', updated_at = now() WHERE id = $1;

-- name: EndReview :exec
UPDATE ingestions SET status = $2, updated_at = now() WHERE id = $1;
