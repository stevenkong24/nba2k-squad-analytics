-- name: InsertPlayer :one
INSERT INTO players (display_name, bio) VALUES ($1, $2) RETURNING *;

-- name: GetPlayer :one
SELECT * FROM players WHERE id = $1;

-- name: LockPlayer :one
SELECT * FROM players WHERE id = $1 FOR UPDATE;

-- name: UpdatePlayer :one
UPDATE players SET display_name = $2, bio = $3, archived_at = $4, updated_at = now() WHERE id = $1 RETURNING *;

-- name: ListPlayers :many
SELECT * FROM players WHERE archived_at IS NULL OR sqlc.arg(include_archived)::boolean
ORDER BY lower(display_name), id LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountPlayers :one
SELECT count(*) FROM players WHERE archived_at IS NULL OR sqlc.arg(include_archived)::boolean;

-- name: InsertGamertag :exec
INSERT INTO player_gamertags (player_id, platform, gamertag) VALUES ($1, $2, $3);

-- name: ListGamertags :many
SELECT * FROM player_gamertags WHERE player_id = ANY (sqlc.arg(player_ids)::uuid[])
ORDER BY platform, is_current DESC, created_at DESC, id;

-- name: RetireCurrentGamertag :exec
UPDATE player_gamertags SET is_current = false WHERE player_id = $1 AND platform = $2 AND is_current;

-- name: ReviveGamertag :execrows
UPDATE player_gamertags SET is_current = true, gamertag = sqlc.arg(gamertag)
WHERE player_id = sqlc.arg(player_id) AND platform = sqlc.arg(platform) AND gamertag_key = lower(sqlc.arg(gamertag));
