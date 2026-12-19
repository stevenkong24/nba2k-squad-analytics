-- +goose Up
CREATE TABLE defensive_assignments (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    game_id uuid NOT NULL REFERENCES games (id),
    defender_participant_id uuid NOT NULL,
    opponent_participant_id uuid,
    -- There is no 'assumed': a guess is worked out when read and never stored.
    status text NOT NULL CHECK (status IN ('confirmed', 'unavailable')),
    note text,
    created_at timestamptz NOT NULL DEFAULT now(),
    -- Fixed values that let the foreign keys below check each participant's side.
    defender_side text NOT NULL GENERATED ALWAYS AS ('ours') STORED,
    opponent_side text NOT NULL GENERATED ALWAYS AS ('opponent') STORED,
    FOREIGN KEY (defender_participant_id, game_id, defender_side) REFERENCES game_participants (id, game_id, side),
    FOREIGN KEY (opponent_participant_id, game_id, opponent_side) REFERENCES game_participants (id, game_id, side),
    CONSTRAINT defensive_assignments_opponent CHECK ((status = 'confirmed') = (opponent_participant_id IS NOT NULL)),
    -- One row per pair, and at most one 'unavailable' row per defender.
    UNIQUE NULLS NOT DISTINCT (defender_participant_id, opponent_participant_id)
);
CREATE INDEX defensive_assignments_game ON defensive_assignments (game_id);

-- +goose Down
DROP TABLE defensive_assignments;
