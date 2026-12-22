-- +goose Up
CREATE TABLE squad_goals (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    squad_id uuid NOT NULL REFERENCES squads (id),
    -- The team metrics that analytics.GoalMetric accepts. Win rate and margin are the result itself.
    metric text NOT NULL CHECK (metric IN ('points_scored', 'points_conceded', 'rebounds', 'assists', 'steals', 'blocks',
        'turnovers', 'fouls', 'fgm', 'fga', 'three_made', 'three_attempts', 'two_made', 'two_attempts', 'ftm', 'fta',
        'fg_pct', 'three_pct', 'two_pct', 'ft_pct', 'efg_pct', 'ts_pct', 'ast_to', 'rebound_margin', 'opponent_fg_pct',
        'opponent_three_pct', 'opponent_efg_pct', 'opponent_rebounds', 'turnovers_forced')),
    direction text NOT NULL CHECK (direction IN ('at_most', 'at_least')),
    target double precision NOT NULL,
    archived_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT squad_goals_target CHECK (CASE WHEN metric LIKE '%\_pct' THEN target BETWEEN 0 AND 1
        WHEN metric = 'rebound_margin' THEN target BETWEEN -300 AND 300 ELSE target BETWEEN 0 AND 300 END)
);
CREATE UNIQUE INDEX squad_goals_active ON squad_goals (squad_id, metric, direction, target) WHERE archived_at IS NULL;

-- +goose Down
DROP TABLE squad_goals;
