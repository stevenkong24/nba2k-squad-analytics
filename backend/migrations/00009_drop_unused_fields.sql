-- +goose Up
DROP INDEX player_gamertags_one_current;
ALTER TABLE player_gamertags
    DROP CONSTRAINT player_gamertags_unique_tag,
    DROP COLUMN platform,
    ADD CONSTRAINT player_gamertags_unique_tag UNIQUE (gamertag_key);
CREATE UNIQUE INDEX player_gamertags_one_current ON player_gamertags (player_id) WHERE is_current;

DROP INDEX games_by_squad;
ALTER TABLE games DROP COLUMN played_at, DROP COLUMN played_at_precision;
CREATE INDEX games_by_squad ON games (squad_id, created_at DESC, id);

ALTER TABLE player_game_stats DROP COLUMN minutes, DROP COLUMN oreb, DROP COLUMN dreb, DROP COLUMN plus_minus;
ALTER TABLE game_team_stats DROP COLUMN oreb, DROP COLUMN dreb;

-- +goose Down
-- The dropped values cannot come back: every gamertag becomes an Xbox one, and a game's date becomes the day it was added.
ALTER TABLE game_team_stats
    ADD COLUMN oreb smallint CHECK (oreb >= 0),
    ADD COLUMN dreb smallint CHECK (dreb >= 0),
    ADD CHECK (oreb <= reb), ADD CHECK (dreb <= reb);
ALTER TABLE player_game_stats
    ADD COLUMN minutes smallint CHECK (minutes >= 0),
    ADD COLUMN oreb smallint CHECK (oreb >= 0),
    ADD COLUMN dreb smallint CHECK (dreb >= 0),
    ADD COLUMN plus_minus smallint,
    ADD CHECK (oreb <= reb), ADD CHECK (dreb <= reb);

DROP INDEX games_by_squad;
ALTER TABLE games
    ADD COLUMN played_at timestamptz,
    ADD COLUMN played_at_precision text NOT NULL DEFAULT 'day' CHECK (played_at_precision IN ('minute', 'day'));
UPDATE games SET played_at = created_at;
ALTER TABLE games ALTER COLUMN played_at SET NOT NULL, ALTER COLUMN played_at_precision DROP DEFAULT;
CREATE INDEX games_by_squad ON games (squad_id, played_at DESC, id);

DROP INDEX player_gamertags_one_current;
ALTER TABLE player_gamertags
    ADD COLUMN platform text NOT NULL DEFAULT 'xbox' CHECK (platform IN ('playstation', 'xbox', 'switch', 'pc')),
    DROP CONSTRAINT player_gamertags_unique_tag,
    ADD CONSTRAINT player_gamertags_unique_tag UNIQUE (platform, gamertag_key);
ALTER TABLE player_gamertags ALTER COLUMN platform DROP DEFAULT;
CREATE UNIQUE INDEX player_gamertags_one_current ON player_gamertags (player_id, platform) WHERE is_current;
