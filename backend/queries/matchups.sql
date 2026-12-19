-- name: ListAssignments :many
SELECT * FROM defensive_assignments WHERE game_id = $1 ORDER BY defender_participant_id, opponent_participant_id;

-- name: DeleteAssignments :exec
DELETE FROM defensive_assignments WHERE game_id = $1;

-- name: InsertAssignment :exec
INSERT INTO defensive_assignments (game_id, defender_participant_id, opponent_participant_id, status) VALUES ($1, $2, $3, $4);

-- name: ListGameRows :many
SELECT * FROM game_participants WHERE game_id = $1 ORDER BY side DESC, slot;

-- name: GetReadMatchups :one
SELECT coalesce(x.payload -> 'matchups', '[]')::jsonb AS matchups FROM games g JOIN extractions x ON x.ingestion_id = g.ingestion_id
WHERE g.id = $1 AND x.status = 'succeeded' ORDER BY x.attempt DESC LIMIT 1;
