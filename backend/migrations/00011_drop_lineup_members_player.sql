-- +goose Up
-- No query looks up lineups by player: reports filter them after loading, and players are never deleted.
DROP INDEX lineup_members_player;

-- +goose Down
CREATE INDEX lineup_members_player ON lineup_members (player_id, build_id);
