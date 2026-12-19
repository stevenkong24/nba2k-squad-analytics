-- +goose Up
CREATE TABLE lineups (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    squad_id uuid NOT NULL REFERENCES squads (id),
    size smallint NOT NULL CHECK (size BETWEEN 2 AND 4),
    signature text NOT NULL CHECK (signature <> ''),
    UNIQUE (squad_id, signature)
);

CREATE TABLE lineup_members (
    lineup_id uuid NOT NULL REFERENCES lineups (id) ON DELETE CASCADE,
    player_id uuid NOT NULL,
    build_id uuid NOT NULL,
    position_played text NOT NULL CHECK (position_played IN ('PG', 'SG', 'SF', 'PF', 'C')),
    PRIMARY KEY (lineup_id, player_id),
    FOREIGN KEY (build_id, player_id) REFERENCES builds (id, player_id)
);
CREATE INDEX lineup_members_player ON lineup_members (player_id, build_id);

CREATE TABLE lineup_games (
    lineup_id uuid NOT NULL REFERENCES lineups (id) ON DELETE CASCADE,
    game_id uuid NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    PRIMARY KEY (lineup_id, game_id)
);
CREATE INDEX lineup_games_game ON lineup_games (game_id);

CREATE TABLE analytics_snapshots (
    squad_id uuid NOT NULL REFERENCES squads (id),
    subject_type text NOT NULL CHECK (subject_type <> ''),
    subject_key text NOT NULL,
    formula_version integer NOT NULL,
    data_revision bigint NOT NULL,
    games integer NOT NULL CHECK (games >= 0),
    payload jsonb NOT NULL,
    computed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (squad_id, subject_type, subject_key)
);

-- Any change to verified data makes every stored result of that squad stale.
-- +goose StatementBegin
CREATE FUNCTION raise_data_revision() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    changed record;
    squad uuid;
BEGIN
    IF TG_OP = 'DELETE' THEN changed := OLD; ELSE changed := NEW; END IF;
    IF TG_TABLE_NAME = 'games' THEN
        squad := changed.squad_id;
    ELSIF TG_TABLE_NAME = 'player_game_stats' THEN
        SELECT g.squad_id INTO squad FROM game_participants p JOIN games g ON g.id = p.game_id
        WHERE p.id = changed.participant_id;
    ELSE
        SELECT g.squad_id INTO squad FROM games g WHERE g.id = changed.game_id;
    END IF;
    UPDATE squads SET data_revision = data_revision + 1 WHERE id = squad;
    RETURN NULL;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER games_revision AFTER INSERT OR UPDATE OR DELETE ON games
    FOR EACH ROW EXECUTE FUNCTION raise_data_revision();
CREATE TRIGGER game_participants_revision AFTER INSERT OR UPDATE OR DELETE ON game_participants
    FOR EACH ROW EXECUTE FUNCTION raise_data_revision();
CREATE TRIGGER player_game_stats_revision AFTER INSERT OR UPDATE OR DELETE ON player_game_stats
    FOR EACH ROW EXECUTE FUNCTION raise_data_revision();
CREATE TRIGGER game_team_stats_revision AFTER INSERT OR UPDATE OR DELETE ON game_team_stats
    FOR EACH ROW EXECUTE FUNCTION raise_data_revision();
CREATE TRIGGER defensive_assignments_revision AFTER INSERT OR UPDATE OR DELETE ON defensive_assignments
    FOR EACH ROW EXECUTE FUNCTION raise_data_revision();

-- +goose Down
DROP TRIGGER defensive_assignments_revision ON defensive_assignments;
DROP TRIGGER game_team_stats_revision ON game_team_stats;
DROP TRIGGER player_game_stats_revision ON player_game_stats;
DROP TRIGGER game_participants_revision ON game_participants;
DROP TRIGGER games_revision ON games;
DROP FUNCTION raise_data_revision;
DROP TABLE analytics_snapshots;
DROP TABLE lineup_games;
DROP TABLE lineup_members;
DROP TABLE lineups;
