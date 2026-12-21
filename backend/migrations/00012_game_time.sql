-- +goose Up
-- Xbox names a screenshot after the moment it was taken, in UTC: "NBA 2K27 (XBOX Series X_S)-2026_12_20-05_36_01.png".
-- +goose StatementBegin
CREATE FUNCTION screenshot_time(name text) RETURNS timestamptz LANGUAGE plpgsql IMMUTABLE AS $$
DECLARE
    m text[] := regexp_match(name, '(\d{4})_(\d\d)_(\d\d)-(\d\d)_(\d\d)_(\d\d)\.[A-Za-z]+$');
BEGIN
    IF m IS NULL THEN
        RETURN NULL;
    END IF;
    RETURN make_timestamptz(m[1]::int, m[2]::int, m[3]::int, m[4]::int, m[5]::int, m[6]::int, 'UTC');
EXCEPTION WHEN data_exception THEN
    RETURN NULL; -- an impossible date, such as 30 February
END
$$;
-- +goose StatementEnd

-- The earliest screenshot of a game's ingestion that has a time in its name.
-- +goose StatementBegin
CREATE FUNCTION ingestion_time(ingestion uuid) RETURNS timestamptz LANGUAGE sql STABLE AS $$
    SELECT min(screenshot_time(u.original_filename))
    FROM ingestion_uploads iu JOIN uploads u ON u.id = iu.upload_id WHERE iu.ingestion_id = ingestion
$$;
-- +goose StatementEnd

ALTER TABLE games ADD COLUMN played_at timestamptz;
UPDATE games SET played_at = ingestion_time(ingestion_id);

DROP INDEX games_by_squad;
CREATE INDEX games_by_squad ON games (squad_id, coalesce(played_at, created_at) DESC, id);

-- +goose Down
DROP INDEX games_by_squad;
CREATE INDEX games_by_squad ON games (squad_id, created_at DESC, id);
ALTER TABLE games DROP COLUMN played_at;
DROP FUNCTION ingestion_time(uuid);
DROP FUNCTION screenshot_time(text);
