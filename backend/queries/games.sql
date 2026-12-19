-- name: InsertGame :one
INSERT INTO games (squad_id, edition, ingestion_id, our_score, opponent_score, result, ended_early, opponent_name, metadata, fingerprint)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id;

-- name: GetGame :one
SELECT * FROM games WHERE squad_id = $1 AND id = $2;

-- name: GetGameByIngestion :one
SELECT * FROM games WHERE squad_id = $1 AND ingestion_id = $2;

-- name: InsertParticipant :one
INSERT INTO game_participants (game_id, side, slot, gamertag, is_ai, player_id, build_id, position_played)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id;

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
