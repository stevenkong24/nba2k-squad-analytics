-- name: ListCountedGames :many
SELECT * FROM games WHERE squad_id = $1 AND voided_at IS NULL AND (sqlc.narg(edition)::text IS NULL OR edition = sqlc.narg(edition))
ORDER BY coalesce(played_at, created_at), id;

-- name: ListCountedRows :many
SELECT p.game_id, p.id, p.side, p.is_ai, p.player_id, p.build_id, p.position_played, p.left_early, b.position AS build_position,
    s.pts, s.reb, s.ast, s.stl, s.blk, s.pf, s.tov, s.fgm, s.fga, s.tpm, s.tpa, s.ftm, s.fta
FROM game_participants p JOIN games g ON g.id = p.game_id JOIN player_game_stats s ON s.participant_id = p.id
LEFT JOIN builds b ON b.id = p.build_id
WHERE g.squad_id = $1 AND g.voided_at IS NULL ORDER BY p.game_id, p.side, p.slot;

-- name: ListCountedTotals :many
SELECT t.* FROM game_team_stats t JOIN games g ON g.id = t.game_id WHERE g.squad_id = $1 AND g.voided_at IS NULL;

-- name: ListCountedAssignments :many
SELECT a.* FROM defensive_assignments a JOIN games g ON g.id = a.game_id WHERE g.squad_id = $1 AND g.voided_at IS NULL
ORDER BY a.defender_participant_id, a.opponent_participant_id;

-- name: ListLineupPlaces :many
SELECT m.lineup_id, l.size, m.player_id, m.build_id, m.position_played
FROM lineup_members m JOIN lineups l ON l.id = m.lineup_id WHERE l.squad_id = $1 ORDER BY m.lineup_id, m.player_id;

-- name: ListLineupLinks :many
SELECT x.lineup_id, x.game_id FROM lineup_games x JOIN lineups l ON l.id = x.lineup_id WHERE l.squad_id = $1;

-- name: ListSquadPeople :many
SELECT p.id, p.display_name FROM players p
WHERE p.id IN (SELECT m.player_id FROM squad_memberships m WHERE m.squad_id = $1
    UNION SELECT r.player_id FROM game_participants r JOIN games g ON g.id = r.game_id WHERE g.squad_id = $1 AND r.side = 'ours')
ORDER BY lower(p.display_name), p.id;

-- name: ListBuildsOfPlayers :many
SELECT id, player_id, nickname, position, archived_at FROM builds WHERE player_id = ANY (sqlc.arg(player_ids)::uuid[])
    AND (sqlc.narg(edition)::text IS NULL OR edition = sqlc.narg(edition)) ORDER BY id;

-- name: GetSnapshot :one
SELECT payload, computed_at FROM analytics_snapshots
WHERE squad_id = $1 AND subject_type = $2 AND subject_key = $3 AND data_revision = $4 AND formula_version = $5;

-- name: SaveSnapshot :exec
INSERT INTO analytics_snapshots (squad_id, subject_type, subject_key, formula_version, data_revision, games, payload, computed_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (squad_id, subject_type, subject_key) DO UPDATE SET formula_version = excluded.formula_version,
    data_revision = excluded.data_revision, games = excluded.games, payload = excluded.payload, computed_at = excluded.computed_at
WHERE analytics_snapshots.data_revision <= excluded.data_revision;

-- name: ListCurrentSnapshots :many
SELECT a.* FROM analytics_snapshots a JOIN squads s ON s.id = a.squad_id AND s.data_revision = a.data_revision
WHERE a.formula_version = $1 ORDER BY a.squad_id, a.subject_type, a.subject_key;

-- name: DeleteSnapshot :exec
DELETE FROM analytics_snapshots WHERE squad_id = $1 AND subject_type = $2 AND subject_key = $3;
