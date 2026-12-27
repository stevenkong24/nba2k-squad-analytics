-- name: InsertBuild :one
INSERT INTO builds (player_id, edition, nickname, position, height_in, weight_lb, wingspan_in, overall, ingestion_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING *;

-- name: GetBuild :one
SELECT * FROM builds WHERE id = $1;

-- name: GetBuildByIngestion :one
SELECT * FROM builds WHERE ingestion_id = $1;

-- name: LockBuild :one
SELECT * FROM builds WHERE id = $1 FOR UPDATE;

-- name: UpdateBuild :exec
UPDATE builds SET nickname = $2, position = $3, height_in = $4, weight_lb = $5, wingspan_in = $6, overall = $7,
    archived_at = $8, updated_at = now() WHERE id = $1;

-- name: ListBuilds :many
SELECT * FROM builds WHERE player_id = $1 AND (archived_at IS NULL OR sqlc.arg(include_archived)::boolean)
ORDER BY lower(nickname), id LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountBuilds :one
SELECT count(*) FROM builds WHERE player_id = $1 AND (archived_at IS NULL OR sqlc.arg(include_archived)::boolean);

-- name: ListAttributeDefinitions :many
SELECT * FROM attribute_definitions WHERE edition = ANY (sqlc.arg(editions)::text[]) ORDER BY edition, sort_order;

-- name: ListBuildAttributes :many
SELECT * FROM build_attributes WHERE build_id = ANY (sqlc.arg(build_ids)::uuid[]);

-- name: DeleteBuildAttributes :exec
DELETE FROM build_attributes WHERE build_id = $1;

-- name: InsertBuildAttributes :exec
INSERT INTO build_attributes (build_id, edition, key, value)
SELECT sqlc.arg(build_id), sqlc.arg(edition), unnest(sqlc.arg(keys)::text[]), unnest(sqlc.arg(ratings)::smallint[]);

-- name: ListBuildOwners :many
SELECT id, player_id, edition FROM builds WHERE id = ANY (sqlc.arg(ids)::uuid[]);

-- name: ListActiveBuildsOf :many
SELECT * FROM builds WHERE player_id = ANY (sqlc.arg(player_ids)::uuid[]) AND edition = $1 AND archived_at IS NULL
ORDER BY lower(nickname), id;

-- name: ImportBuild :one
INSERT INTO builds (id, player_id, edition, nickname, position, height_in, weight_lb, wingspan_in, overall, ingestion_id, archived_at,
    created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
ON CONFLICT (id) DO UPDATE SET nickname = excluded.nickname, position = excluded.position, height_in = excluded.height_in,
    weight_lb = excluded.weight_lb, wingspan_in = excluded.wingspan_in, overall = excluded.overall, archived_at = excluded.archived_at,
    created_at = excluded.created_at, updated_at = excluded.updated_at
RETURNING *;
