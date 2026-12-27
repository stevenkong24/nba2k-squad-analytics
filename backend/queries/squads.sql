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

-- name: InsertGoal :one
INSERT INTO squad_goals (squad_id, metric, direction, target) VALUES ($1, $2, $3, $4) RETURNING *;

-- name: LockGoal :one
SELECT * FROM squad_goals WHERE id = $1 AND squad_id = $2 FOR UPDATE;

-- name: UpdateGoal :one
UPDATE squad_goals SET metric = $3, direction = $4, target = $5, archived_at = $6, updated_at = now()
WHERE id = $1 AND squad_id = $2 RETURNING *;

-- name: ListActiveGoals :many
SELECT * FROM squad_goals WHERE squad_id = $1 AND archived_at IS NULL ORDER BY created_at, id;

-- name: ImportSquad :exec
INSERT INTO squads (id, name, created_at, updated_at) VALUES ($1, $2, $3, $4);

-- name: ImportMembership :exec
INSERT INTO squad_memberships (squad_id, player_id, joined_at) VALUES ($1, $2, $3);

-- name: ImportGoal :exec
INSERT INTO squad_goals (id, squad_id, metric, direction, target) VALUES ($1, $2, $3, $4, $5);
