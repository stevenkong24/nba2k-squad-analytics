-- Only one sync at a time, and nothing else writes source data while it reads and writes.
-- name: LockForSync :exec
LOCK TABLE sync_state, squads, players, player_gamertags, squad_memberships, squad_goals, uploads, ingestions, ingestion_uploads, extractions,
    builds, build_attributes, games, game_participants, player_game_stats, game_team_stats, defensive_assignments, audit_log
    IN SHARE ROW EXCLUSIVE MODE;

-- name: GetSyncedCommit :one
SELECT commit_id FROM sync_state;

-- name: SetSyncedCommit :exec
INSERT INTO sync_state (commit_id) VALUES ($1) ON CONFLICT (only_row) DO UPDATE SET commit_id = excluded.commit_id, synced_at = now();

-- name: ListAllSquads :many
SELECT * FROM squads ORDER BY id;

-- name: ListAllPlayers :many
SELECT * FROM players ORDER BY id;

-- name: ListAllGamertags :many
SELECT * FROM player_gamertags ORDER BY gamertag_key;

-- name: ListAllMemberships :many
SELECT * FROM squad_memberships ORDER BY squad_id, player_id, joined_at;

-- name: ListAllGoals :many
SELECT * FROM squad_goals ORDER BY id;

-- name: ListAllBuilds :many
SELECT * FROM builds ORDER BY id;

-- name: ListAllGames :many
SELECT * FROM games ORDER BY id;

-- name: ListAllAssignments :many
SELECT * FROM defensive_assignments ORDER BY game_id, defender_participant_id, opponent_participant_id;

-- name: ListAllAuditEntries :many
SELECT * FROM audit_log ORDER BY id;

-- An unfinished import stays on its own computer.
-- name: ListConfirmedIngestions :many
SELECT * FROM ingestions WHERE status = 'confirmed' ORDER BY id;

-- name: ListConfirmedScreenshots :many
SELECT iu.ingestion_id, iu.ordinal, u.squad_id, u.sha256, u.mime_type, u.byte_size, u.original_filename, u.created_at
FROM ingestions i JOIN ingestion_uploads iu ON iu.ingestion_id = i.id JOIN uploads u ON u.id = iu.upload_id
WHERE i.status = 'confirmed' ORDER BY iu.ingestion_id, iu.ordinal;

-- name: ListConfirmedExtractions :many
SELECT x.* FROM extractions x JOIN ingestions i ON i.id = x.ingestion_id
WHERE i.status = 'confirmed' AND x.status IN ('succeeded', 'failed') ORDER BY x.ingestion_id, x.attempt;

-- name: PutSquad :exec
INSERT INTO squads (id, name, created_at, updated_at) VALUES ($1, $2, $3, $4)
ON CONFLICT (id) DO UPDATE SET name = excluded.name, created_at = excluded.created_at, updated_at = excluded.updated_at;

-- name: PutPlayer :exec
INSERT INTO players (id, display_name, bio, archived_at, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (id) DO UPDATE SET display_name = excluded.display_name, bio = excluded.bio, archived_at = excluded.archived_at,
    created_at = excluded.created_at, updated_at = excluded.updated_at;

-- name: PutGamertag :exec
INSERT INTO player_gamertags (player_id, gamertag, is_current, created_at) VALUES ($1, $2, false, $3)
ON CONFLICT (gamertag_key) DO UPDATE SET gamertag = excluded.gamertag, created_at = excluded.created_at;

-- name: SetCurrentGamertag :execrows
UPDATE player_gamertags SET is_current = true WHERE player_id = $1 AND gamertag_key = lower(sqlc.arg(gamertag));

-- name: SetMembershipEnd :execrows
UPDATE squad_memberships SET left_at = $4 WHERE squad_id = $1 AND player_id = $2 AND joined_at = $3;

-- name: PutMembership :exec
INSERT INTO squad_memberships (squad_id, player_id, joined_at, left_at) VALUES ($1, $2, $3, $4);

-- Two goals, builds or games may swap what only one active row can have. So a changed row steps aside first.
-- name: ParkGoals :exec
UPDATE squad_goals SET archived_at = coalesce(archived_at, now()) WHERE id = ANY (sqlc.arg(ids)::uuid[]);

-- name: PutGoal :exec
INSERT INTO squad_goals (id, squad_id, metric, direction, target, archived_at, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (id) DO UPDATE SET metric = excluded.metric, direction = excluded.direction, target = excluded.target,
    archived_at = excluded.archived_at, created_at = excluded.created_at, updated_at = excluded.updated_at;

-- name: ParkBuilds :exec
UPDATE builds SET archived_at = coalesce(archived_at, now()) WHERE id = ANY (sqlc.arg(ids)::uuid[]);

-- name: ParkGames :exec
UPDATE games SET voided_at = coalesce(voided_at, now()) WHERE id = ANY (sqlc.arg(ids)::uuid[]);

-- name: PutUpload :exec
INSERT INTO uploads (squad_id, sha256, mime_type, byte_size, original_filename, created_at) VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (squad_id, sha256) DO NOTHING;

-- name: PutIngestion :exec
INSERT INTO ingestions (id, squad_id, edition, kind, status, draft, revision, created_at, updated_at)
VALUES ($1, $2, $3, $4, 'confirmed', $5, $6, $7, $8)
ON CONFLICT (id) DO UPDATE SET status = excluded.status, draft = excluded.draft, revision = excluded.revision, created_at = excluded.created_at, updated_at = excluded.updated_at;

-- name: PutIngestionUpload :exec
INSERT INTO ingestion_uploads (ingestion_id, upload_id, squad_id, ordinal)
SELECT sqlc.arg(ingestion_id), u.id, u.squad_id, sqlc.arg(ordinal) FROM uploads u WHERE u.squad_id = sqlc.arg(squad_id) AND u.sha256 = sqlc.arg(sha256)
ON CONFLICT (ingestion_id, upload_id) DO NOTHING;

-- An older backup can hold an attempt that was still open, and its finished version arrives now.
-- name: DeleteOpenExtractions :exec
DELETE FROM extractions WHERE ingestion_id = $1 AND status IN ('queued', 'running');

-- name: PutExtraction :exec
INSERT INTO extractions (id, ingestion_id, attempt, status, provider, model, prompt_version, raw_response, payload, error, created_at, finished_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) ON CONFLICT (id) DO NOTHING;

-- name: DeleteAllParticipants :exec
DELETE FROM game_participants WHERE game_id = $1;

-- name: PutAuditEntry :exec
INSERT INTO audit_log (id, squad_id, entity_type, entity_id, action, before, after, reason, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (id) DO NOTHING;
