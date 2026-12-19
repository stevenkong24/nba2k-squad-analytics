-- name: InsertUpload :exec
INSERT INTO uploads (squad_id, sha256, mime_type, byte_size, original_filename) VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (squad_id, sha256) DO NOTHING;

-- name: GetUploadByHash :one
SELECT * FROM uploads WHERE squad_id = $1 AND sha256 = $2;

-- name: GetUpload :one
SELECT * FROM uploads WHERE squad_id = $1 AND id = $2;

-- name: ListUploadHashes :many
SELECT DISTINCT sha256 FROM uploads ORDER BY sha256;
