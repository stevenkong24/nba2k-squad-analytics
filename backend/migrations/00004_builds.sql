-- +goose Up
CREATE TABLE attribute_definitions (
    edition text NOT NULL REFERENCES game_editions (code),
    key text NOT NULL CHECK (key ~ '^[a-z][a-z0-9_]*$'),
    label text NOT NULL CHECK (btrim(label) <> ''),
    category text NOT NULL CHECK (category <> ''),
    min_value smallint NOT NULL,
    max_value smallint NOT NULL,
    sort_order smallint NOT NULL,
    PRIMARY KEY (edition, key),
    UNIQUE (edition, sort_order),
    CHECK (min_value <= max_value)
);

-- Labels and order are from the Attribute Upgrades screen, left to right. See docs/screenshot-ingestion.md.
INSERT INTO attribute_definitions (edition, key, label, category, min_value, max_value, sort_order) VALUES
    ('nba2k27', 'close_shot', 'Close Shot', 'finishing', 25, 99, 1),
    ('nba2k27', 'driving_layup', 'Driving Layup', 'finishing', 25, 99, 2),
    ('nba2k27', 'driving_dunk', 'Driving Dunk', 'finishing', 25, 99, 3),
    ('nba2k27', 'standing_dunk', 'Standing Dunk', 'finishing', 25, 99, 4),
    ('nba2k27', 'post_control', 'Post Control', 'finishing', 25, 99, 5),
    ('nba2k27', 'mid_range_shot', 'Mid-Range Shot', 'shooting', 25, 99, 6),
    ('nba2k27', 'three_point_shot', 'Three-Point Shot', 'shooting', 25, 99, 7),
    ('nba2k27', 'free_throw', 'Free Throw', 'shooting', 25, 99, 8),
    ('nba2k27', 'pass_accuracy', 'Pass Accuracy', 'playmaking', 25, 99, 9),
    ('nba2k27', 'ball_handle', 'Ball Handle', 'playmaking', 25, 99, 10),
    ('nba2k27', 'speed_with_ball', 'Speed With Ball', 'playmaking', 25, 99, 11),
    ('nba2k27', 'interior_defense', 'Interior Defense', 'defense', 25, 99, 12),
    ('nba2k27', 'perimeter_defense', 'Perimeter Defense', 'defense', 25, 99, 13),
    ('nba2k27', 'steal', 'Steal', 'defense', 25, 99, 14),
    ('nba2k27', 'block', 'Block', 'defense', 25, 99, 15),
    ('nba2k27', 'offensive_rebound', 'Offensive Rebound', 'rebounding', 25, 99, 16),
    ('nba2k27', 'defensive_rebound', 'Defensive Rebound', 'rebounding', 25, 99, 17),
    ('nba2k27', 'speed', 'Speed', 'physicals', 25, 99, 18),
    ('nba2k27', 'agility', 'Agility', 'physicals', 25, 99, 19),
    ('nba2k27', 'strength', 'Strength', 'physicals', 25, 99, 20),
    ('nba2k27', 'vertical', 'Vertical', 'physicals', 25, 99, 21);

CREATE TABLE builds (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    player_id uuid NOT NULL REFERENCES players (id),
    edition text NOT NULL REFERENCES game_editions (code),
    nickname text NOT NULL CHECK (nickname <> '' AND nickname = btrim(nickname)),
    position text NOT NULL CHECK (position IN ('PG', 'SG', 'SF', 'PF', 'C')),
    height_in smallint CHECK (height_in > 0),
    weight_lb smallint CHECK (weight_lb > 0),
    wingspan_in smallint CHECK (wingspan_in > 0),
    overall smallint CHECK (overall BETWEEN 0 AND 99),
    ingestion_id uuid UNIQUE, -- the ingestion migration adds the foreign key
    archived_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, player_id),
    UNIQUE (id, edition)
);
CREATE UNIQUE INDEX builds_active_nickname ON builds (player_id, edition, lower(nickname)) WHERE archived_at IS NULL;

CREATE TABLE build_attributes (
    build_id uuid NOT NULL,
    edition text NOT NULL,
    key text NOT NULL,
    value smallint NOT NULL CHECK (value BETWEEN 0 AND 99),
    PRIMARY KEY (build_id, key),
    FOREIGN KEY (build_id, edition) REFERENCES builds (id, edition),
    FOREIGN KEY (edition, key) REFERENCES attribute_definitions (edition, key)
);

-- +goose Down
DROP TABLE build_attributes;
DROP TABLE builds;
DROP TABLE attribute_definitions;
