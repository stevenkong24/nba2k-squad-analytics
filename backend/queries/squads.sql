-- name: InsertSquad :one
INSERT INTO squads (name) VALUES ($1) RETURNING *;

-- name: GetSquad :one
SELECT * FROM squads WHERE id = $1;

-- name: LockSquad :one
SELECT * FROM squads WHERE id = $1 FOR UPDATE;

-- name: RenameSquad :one
UPDATE squads SET name = $2, updated_at = now() WHERE id = $1 RETURNING *;

-- name: ListSquads :many
SELECT * FROM squads ORDER BY lower(name), id LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountSquads :one
SELECT count(*) FROM squads;

-- name: InsertMembership :one
INSERT INTO squad_memberships (squad_id, player_id) VALUES ($1, $2) RETURNING *;

-- name: EndMembership :one
UPDATE squad_memberships SET left_at = now() WHERE squad_id = $1 AND player_id = $2 AND left_at IS NULL RETURNING *;

-- name: ListMembers :many
SELECT m.player_id, p.display_name, m.joined_at
FROM squad_memberships m JOIN players p ON p.id = m.player_id
WHERE m.squad_id = $1 AND m.left_at IS NULL
ORDER BY lower(p.display_name), p.id LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountMembers :one
SELECT count(*) FROM squad_memberships WHERE squad_id = $1 AND left_at IS NULL;
