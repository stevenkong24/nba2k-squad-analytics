-- +goose Up
-- Analytics say how often a build played out of its position, so a corrected build position makes results stale.
-- +goose StatementBegin
CREATE FUNCTION raise_build_revision() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE squads SET data_revision = data_revision + 1
    WHERE id IN (SELECT g.squad_id FROM game_participants p JOIN games g ON g.id = p.game_id WHERE p.build_id = NEW.id);
    RETURN NULL;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER builds_position_revision AFTER UPDATE OF position ON builds
    FOR EACH ROW WHEN (OLD.position <> NEW.position) EXECUTE FUNCTION raise_build_revision();

-- +goose Down
DROP TRIGGER builds_position_revision ON builds;
DROP FUNCTION raise_build_revision;
