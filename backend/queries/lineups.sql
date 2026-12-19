-- name: ClearLineupGame :exec
DELETE FROM lineup_games WHERE game_id = $1;

-- name: InsertLineups :exec
INSERT INTO lineups (squad_id, size, signature)
SELECT $1, unnest(sqlc.arg(sizes)::smallint[]), unnest(sqlc.arg(signatures)::text[])
ON CONFLICT (squad_id, signature) DO NOTHING;

-- name: InsertLineupMembers :exec
INSERT INTO lineup_members (lineup_id, player_id, build_id, position_played)
SELECT l.id, u.player_id, u.build_id, u.position_played
FROM (SELECT unnest(sqlc.arg(signatures)::text[]) AS signature, unnest(sqlc.arg(player_ids)::uuid[]) AS player_id,
        unnest(sqlc.arg(build_ids)::uuid[]) AS build_id, unnest(sqlc.arg(positions)::text[]) AS position_played) u
    JOIN lineups l ON l.squad_id = $1 AND l.signature = u.signature
ON CONFLICT DO NOTHING;

-- name: LinkLineupGame :exec
INSERT INTO lineup_games (lineup_id, game_id)
SELECT l.id, sqlc.arg(game_id)::uuid FROM lineups l WHERE l.squad_id = $1 AND l.signature = ANY (sqlc.arg(signatures)::text[]);

-- name: ListGameIDs :many
SELECT id FROM games ORDER BY id;

-- name: GetLineupSource :many
SELECT g.squad_id, p.player_id, p.build_id, p.position_played
FROM games g JOIN game_participants p ON p.game_id = g.id
WHERE g.id = $1 AND g.voided_at IS NULL AND p.side = 'ours' AND p.player_id IS NOT NULL
ORDER BY p.player_id;

-- name: ListLineupSources :many
SELECT g.id AS game_id, p.player_id, p.build_id, p.position_played
FROM games g JOIN game_participants p ON p.game_id = g.id
WHERE g.voided_at IS NULL AND p.side = 'ours' AND p.player_id IS NOT NULL ORDER BY g.id, p.player_id;

-- name: ListAllLineupMembers :many
SELECT l.id, l.squad_id, l.size, l.signature, m.player_id, m.build_id, m.position_played
FROM lineups l LEFT JOIN lineup_members m ON m.lineup_id = l.id ORDER BY l.id, m.player_id;

-- name: ListAllLineupLinks :many
SELECT x.game_id, x.lineup_id, (l.squad_id = g.squad_id)::boolean AS same_squad
FROM lineup_games x JOIN lineups l ON l.id = x.lineup_id JOIN games g ON g.id = x.game_id;

-- name: DeleteLineup :exec
DELETE FROM lineups WHERE id = $1;
