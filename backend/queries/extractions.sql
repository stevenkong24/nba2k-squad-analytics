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
SELECT sqlc.embed(i), b.id AS build_id, g.id AS game_id
FROM ingestions i LEFT JOIN builds b ON b.ingestion_id = i.id LEFT JOIN games g ON g.ingestion_id = i.id
WHERE i.squad_id = $1 AND i.id = $2;

-- name: FindIngestionByUploads :one
SELECT i.id FROM ingestions i JOIN ingestion_uploads u ON u.ingestion_id = i.id
WHERE i.squad_id = $1 AND i.kind = $2 AND i.status <> 'discarded' AND u.upload_id = ANY (sqlc.arg(upload_ids)::uuid[])
ORDER BY i.created_at, i.id LIMIT 1;

-- name: ListSquadIngestions :many
SELECT i.id, i.kind, i.status, i.created_at, b.id AS build_id, g.id AS game_id,
    ARRAY(SELECT u.upload_id FROM ingestion_uploads u WHERE u.ingestion_id = i.id ORDER BY u.ordinal)::uuid[] AS upload_ids
FROM ingestions i LEFT JOIN builds b ON b.ingestion_id = i.id LEFT JOIN games g ON g.ingestion_id = i.id
WHERE i.squad_id = $1 AND (sqlc.arg(status)::text = '' OR i.status = sqlc.arg(status)
        OR sqlc.arg(status) = 'open' AND i.status NOT IN ('confirmed', 'discarded'))
    AND (sqlc.arg(kind)::text = '' OR i.kind = sqlc.arg(kind))
ORDER BY i.created_at DESC, i.id DESC LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountSquadIngestions :one
SELECT count(*) FROM ingestions WHERE squad_id = $1 AND (sqlc.arg(status)::text = '' OR status = sqlc.arg(status)
        OR sqlc.arg(status) = 'open' AND status NOT IN ('confirmed', 'discarded'))
    AND (sqlc.arg(kind)::text = '' OR kind = sqlc.arg(kind));

-- name: GetLatestExtraction :one
SELECT * FROM extractions WHERE ingestion_id = $1 ORDER BY attempt DESC LIMIT 1;

-- name: LockSquadIngestion :one
SELECT * FROM ingestions WHERE squad_id = $1 AND id = $2 FOR UPDATE;

-- name: SaveDraft :exec
UPDATE ingestions SET draft = $2, revision = revision + 1, status = 'needs_review', updated_at = now() WHERE id = $1;

-- name: EndReview :exec
UPDATE ingestions SET status = $2, updated_at = now() WHERE id = $1;

-- name: ExtractAgain :exec
UPDATE ingestions SET status = 'extracting', updated_at = now(),
    draft = CASE WHEN sqlc.arg(drop_draft)::boolean THEN NULL ELSE draft END,
    revision = revision + CASE WHEN sqlc.arg(drop_draft)::boolean THEN 1 ELSE 0 END
WHERE id = $1;
