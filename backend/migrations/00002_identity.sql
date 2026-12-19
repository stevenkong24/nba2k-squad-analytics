-- +goose Up
CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    display_name text NOT NULL CHECK (btrim(display_name) <> ''),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE squads (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    name text NOT NULL CHECK (btrim(name) <> ''),
    data_revision bigint NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE players (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id uuid UNIQUE REFERENCES users (id),
    display_name text NOT NULL CHECK (btrim(display_name) <> ''),
    bio text,
    archived_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE player_gamertags (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    player_id uuid NOT NULL REFERENCES players (id),
    platform text NOT NULL CHECK (platform IN ('playstation', 'xbox', 'switch', 'pc')),
    gamertag text NOT NULL CHECK (gamertag <> '' AND gamertag = btrim(gamertag)),
    gamertag_key text NOT NULL GENERATED ALWAYS AS (lower(gamertag)) STORED,
    is_current boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT player_gamertags_unique_tag UNIQUE (platform, gamertag_key),
    -- The game shows this label for computer-controlled players; it never identifies a person.
    CONSTRAINT player_gamertags_not_ai CHECK (lower(gamertag) <> 'ai player')
);
CREATE UNIQUE INDEX player_gamertags_one_current ON player_gamertags (player_id, platform) WHERE is_current;

CREATE TABLE squad_memberships (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    squad_id uuid NOT NULL REFERENCES squads (id),
    player_id uuid NOT NULL REFERENCES players (id),
    joined_at timestamptz NOT NULL DEFAULT now(),
    left_at timestamptz CHECK (left_at >= joined_at)
);
CREATE UNIQUE INDEX squad_memberships_one_active ON squad_memberships (squad_id, player_id) WHERE left_at IS NULL;
CREATE INDEX squad_memberships_player ON squad_memberships (player_id);

-- +goose Down
DROP TABLE squad_memberships;
DROP TABLE player_gamertags;
DROP TABLE players;
DROP TABLE squads;
DROP TABLE users;
