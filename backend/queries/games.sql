-- name: InsertGame :one
INSERT INTO games (squad_id, edition, ingestion_id, our_score, opponent_score, result, ended_early, opponent_name, metadata, fingerprint,
    played_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, ingestion_time($3)) RETURNING id;

-- name: GetGame :one
SELECT * FROM games WHERE squad_id = $1 AND id = $2;

-- name: GetGameByIngestion :one
SELECT * FROM games WHERE squad_id = $1 AND ingestion_id = $2;

-- name: InsertParticipant :one
INSERT INTO game_participants (game_id, side, slot, gamertag, is_ai, player_id, build_id, position_played, left_early)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id;

-- name: InsertPlayerStats :exec
INSERT INTO player_game_stats (participant_id, pts, reb, ast, stl, blk, pf, tov, fgm, fga, tpm, tpa, ftm, fta, extra)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15);

-- name: InsertTeamStats :exec
INSERT INTO game_team_stats (game_id, side, pts, reb, ast, stl, blk, pf, tov, fgm, fga, tpm, tpa, ftm, fta)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15);

-- name: ListParticipants :many
SELECT sqlc.embed(p), sqlc.embed(s), pl.display_name AS player_name, b.nickname AS build_nickname
FROM game_participants p JOIN player_game_stats s ON s.participant_id = p.id
LEFT JOIN players pl ON pl.id = p.player_id LEFT JOIN builds b ON b.id = p.build_id
WHERE p.game_id = ANY (sqlc.arg(game_ids)::uuid[]) ORDER BY p.game_id, p.side DESC, p.slot;

-- name: ListTeamStats :many
SELECT * FROM game_team_stats WHERE game_id = ANY (sqlc.arg(game_ids)::uuid[]);

-- name: ListGamesWithScore :many
SELECT g.id, g.created_at, g.fingerprint,
    ARRAY(SELECT p.side || ':' || lower(p.gamertag) FROM game_participants p
        WHERE p.game_id = g.id AND NOT p.is_ai AND p.gamertag IS NOT NULL)::text[] AS gamertags
FROM games g WHERE g.squad_id = $1 AND g.edition = $2 AND g.our_score = $3 AND g.opponent_score = $4 AND g.voided_at IS NULL
ORDER BY g.created_at DESC;

-- name: CountBuildUse :many
SELECT p.build_id, p.position_played, count(*) AS games
FROM game_participants p JOIN games g ON g.id = p.game_id
WHERE g.squad_id = $1 AND g.voided_at IS NULL AND p.side = 'ours' AND p.player_id = ANY (sqlc.arg(player_ids)::uuid[])
    AND p.build_id IS NOT NULL
GROUP BY p.build_id, p.position_played;

-- name: LockGame :one
SELECT * FROM games WHERE squad_id = $1 AND id = $2 FOR UPDATE;

-- name: ListGames :many
SELECT * FROM games g
WHERE g.squad_id = $1 AND (sqlc.arg(include_voided)::boolean OR g.voided_at IS NULL)
    AND (sqlc.narg(edition)::text IS NULL OR g.edition = sqlc.narg(edition))
    AND (sqlc.narg(result)::text IS NULL OR g.result = sqlc.narg(result))
    AND (sqlc.narg(player_id)::uuid IS NULL AND sqlc.narg(build_id)::uuid IS NULL AND sqlc.narg(position_played)::text IS NULL
        OR EXISTS (SELECT 1 FROM game_participants p WHERE p.game_id = g.id AND p.side = 'ours'
            AND (sqlc.narg(player_id)::uuid IS NULL OR p.player_id = sqlc.narg(player_id))
            AND (sqlc.narg(build_id)::uuid IS NULL OR p.build_id = sqlc.narg(build_id))
            AND (sqlc.narg(position_played)::text IS NULL OR (p.position_played = sqlc.narg(position_played) AND p.player_id IS NOT NULL))))
ORDER BY coalesce(g.played_at, g.created_at) DESC, g.id DESC LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountGames :one
SELECT count(*) FROM games g
WHERE g.squad_id = $1 AND (sqlc.arg(include_voided)::boolean OR g.voided_at IS NULL)
    AND (sqlc.narg(edition)::text IS NULL OR g.edition = sqlc.narg(edition))
    AND (sqlc.narg(result)::text IS NULL OR g.result = sqlc.narg(result))
    AND (sqlc.narg(player_id)::uuid IS NULL AND sqlc.narg(build_id)::uuid IS NULL AND sqlc.narg(position_played)::text IS NULL
        OR EXISTS (SELECT 1 FROM game_participants p WHERE p.game_id = g.id AND p.side = 'ours'
            AND (sqlc.narg(player_id)::uuid IS NULL OR p.player_id = sqlc.narg(player_id))
            AND (sqlc.narg(build_id)::uuid IS NULL OR p.build_id = sqlc.narg(build_id))
            AND (sqlc.narg(position_played)::text IS NULL OR (p.position_played = sqlc.narg(position_played) AND p.player_id IS NOT NULL))));

-- name: ListGameUploads :many
SELECT g.id AS game_id, u.upload_id FROM games g JOIN ingestion_uploads u ON u.ingestion_id = g.ingestion_id
WHERE g.id = ANY (sqlc.arg(game_ids)::uuid[]) ORDER BY g.id, u.ordinal;

-- name: UpdateGame :exec
UPDATE games SET our_score = $2, opponent_score = $3, result = $4, ended_early = $5, opponent_name = $6, metadata = $7,
    fingerprint = $8, revision = revision + 1, updated_at = now() WHERE id = $1;

-- name: ClearPlayers :exec
UPDATE game_participants SET player_id = NULL, build_id = NULL, left_early = NULL WHERE game_id = $1 AND player_id IS NOT NULL;

-- name: UpdateParticipant :exec
UPDATE game_participants SET gamertag = $2, is_ai = $3, player_id = $4, build_id = $5, position_played = $6, left_early = $7 WHERE id = $1;

-- name: DeleteParticipants :exec
DELETE FROM game_participants WHERE id = ANY (sqlc.arg(ids)::uuid[]);

-- name: DeletePlayerStats :exec
DELETE FROM player_game_stats WHERE participant_id = $1;

-- name: DeleteTeamStats :exec
DELETE FROM game_team_stats WHERE game_id = $1;

-- name: CountAssignmentsOf :one
SELECT count(*) FROM defensive_assignments
WHERE defender_participant_id = ANY (sqlc.arg(participant_ids)::uuid[]) OR opponent_participant_id = ANY (sqlc.arg(participant_ids)::uuid[]);

-- name: DeleteAssignmentsOf :exec
DELETE FROM defensive_assignments
WHERE defender_participant_id = ANY (sqlc.arg(participant_ids)::uuid[]) OR opponent_participant_id = ANY (sqlc.arg(participant_ids)::uuid[]);

-- name: SetVoided :exec
UPDATE games SET voided_at = CASE WHEN sqlc.arg(voided)::boolean THEN now() END, revision = revision + 1, updated_at = now() WHERE id = $1;

-- name: ImportGame :exec
INSERT INTO games (id, squad_id, edition, ingestion_id, our_score, opponent_score, result, ended_early, opponent_name, metadata, fingerprint,
    revision, played_at, voided_at, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
ON CONFLICT (id) DO UPDATE SET our_score = excluded.our_score, opponent_score = excluded.opponent_score, result = excluded.result,
    ended_early = excluded.ended_early, opponent_name = excluded.opponent_name, metadata = excluded.metadata, fingerprint = excluded.fingerprint,
    revision = excluded.revision, played_at = excluded.played_at, voided_at = excluded.voided_at, created_at = excluded.created_at,
    updated_at = excluded.updated_at;

-- name: ImportParticipant :exec
INSERT INTO game_participants (id, game_id, side, slot, gamertag, is_ai, player_id, build_id, position_played, left_early)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);
