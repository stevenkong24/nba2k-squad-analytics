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
INSERT INTO player_gamertags (player_id, gamertag) VALUES ($1, $2);

-- name: ListGamertags :many
SELECT * FROM player_gamertags WHERE player_id = ANY (sqlc.arg(player_ids)::uuid[])
ORDER BY is_current DESC, created_at DESC, id;

-- name: RetireCurrentGamertag :exec
UPDATE player_gamertags SET is_current = false WHERE player_id = $1 AND is_current;

-- name: ReviveGamertag :execrows
UPDATE player_gamertags SET is_current = true, gamertag = sqlc.arg(gamertag)
WHERE player_id = sqlc.arg(player_id) AND gamertag_key = lower(sqlc.arg(gamertag));

-- name: ListKnownGamertags :many
SELECT g.player_id, p.display_name, g.gamertag,
    EXISTS (SELECT 1 FROM squad_memberships m WHERE m.player_id = g.player_id AND m.squad_id = $1 AND m.left_at IS NULL) AS is_member
FROM player_gamertags g JOIN players p ON p.id = g.player_id
ORDER BY g.is_current DESC, g.created_at DESC, g.id;

-- name: ListExistingPlayers :many
SELECT id FROM players WHERE id = ANY (sqlc.arg(ids)::uuid[]);

-- name: ImportPlayer :one
INSERT INTO players (id, display_name, bio, archived_at, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: ImportGamertag :exec
INSERT INTO player_gamertags (player_id, gamertag, is_current, created_at) VALUES ($1, $2, $3, $4);
