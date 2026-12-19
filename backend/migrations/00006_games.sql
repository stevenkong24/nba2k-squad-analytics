-- +goose Up
CREATE TABLE games (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    squad_id uuid NOT NULL REFERENCES squads (id),
    edition text NOT NULL REFERENCES game_editions (code),
    ingestion_id uuid NOT NULL UNIQUE,
    played_at timestamptz NOT NULL,
    played_at_precision text NOT NULL CHECK (played_at_precision IN ('minute', 'day')),
    our_score smallint NOT NULL CHECK (our_score >= 0),
    opponent_score smallint NOT NULL CHECK (opponent_score >= 0),
    result text NOT NULL CHECK (result IN ('win', 'loss')),
    ended_early boolean NOT NULL DEFAULT false,
    opponent_name text,
    metadata jsonb NOT NULL DEFAULT '{}',
    fingerprint text,
    revision integer NOT NULL DEFAULT 1,
    voided_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (ingestion_id, squad_id) REFERENCES ingestions (id, squad_id),
    CONSTRAINT games_result_matches_score CHECK (
        ended_early OR (our_score <> opponent_score AND (result = 'win') = (our_score > opponent_score))
    )
);
CREATE UNIQUE INDEX games_active_fingerprint ON games (squad_id, fingerprint) WHERE voided_at IS NULL;
CREATE INDEX games_by_squad ON games (squad_id, played_at DESC, id);

CREATE TABLE game_participants (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    game_id uuid NOT NULL REFERENCES games (id),
    side text NOT NULL CHECK (side IN ('ours', 'opponent')),
    slot smallint NOT NULL CHECK (slot BETWEEN 1 AND 5),
    gamertag text,
    is_ai boolean NOT NULL DEFAULT false,
    player_id uuid REFERENCES players (id),
    build_id uuid,
    position_played text CHECK (position_played IN ('PG', 'SG', 'SF', 'PF', 'C')),
    UNIQUE (game_id, side, slot),
    UNIQUE (game_id, player_id),
    UNIQUE (id, game_id, side),
    FOREIGN KEY (build_id, player_id) REFERENCES builds (id, player_id),
    CONSTRAINT game_participants_ai_is_nobody CHECK (NOT is_ai OR player_id IS NULL),
    -- The composite foreign key is not checked while player_id is null.
    CONSTRAINT game_participants_build_has_player CHECK (build_id IS NULL OR player_id IS NOT NULL),
    CONSTRAINT game_participants_ours_complete CHECK (
        side <> 'ours' OR player_id IS NULL OR (build_id IS NOT NULL AND position_played IS NOT NULL)
    )
);
CREATE INDEX game_participants_player ON game_participants (player_id, build_id) WHERE player_id IS NOT NULL;

CREATE TABLE player_game_stats (
    participant_id uuid PRIMARY KEY REFERENCES game_participants (id) ON DELETE CASCADE,
    minutes smallint CHECK (minutes >= 0),
    pts smallint CHECK (pts >= 0),
    fgm smallint CHECK (fgm >= 0),
    fga smallint CHECK (fga >= 0),
    tpm smallint CHECK (tpm >= 0),
    tpa smallint CHECK (tpa >= 0),
    ftm smallint CHECK (ftm >= 0),
    fta smallint CHECK (fta >= 0),
    oreb smallint CHECK (oreb >= 0),
    dreb smallint CHECK (dreb >= 0),
    reb smallint CHECK (reb >= 0),
    ast smallint CHECK (ast >= 0),
    stl smallint CHECK (stl >= 0),
    blk smallint CHECK (blk >= 0),
    tov smallint CHECK (tov >= 0),
    pf smallint CHECK (pf >= 0),
    plus_minus smallint,
    extra jsonb NOT NULL DEFAULT '{}',
    CHECK (fgm <= fga), CHECK (tpm <= tpa), CHECK (ftm <= fta), CHECK (tpm <= fgm), CHECK (tpa <= fga),
    CHECK (oreb <= reb), CHECK (dreb <= reb)
);

CREATE TABLE game_team_stats (
    game_id uuid NOT NULL REFERENCES games (id),
    side text NOT NULL CHECK (side IN ('ours', 'opponent')),
    pts smallint CHECK (pts >= 0),
    fgm smallint CHECK (fgm >= 0),
    fga smallint CHECK (fga >= 0),
    tpm smallint CHECK (tpm >= 0),
    tpa smallint CHECK (tpa >= 0),
    ftm smallint CHECK (ftm >= 0),
    fta smallint CHECK (fta >= 0),
    oreb smallint CHECK (oreb >= 0),
    dreb smallint CHECK (dreb >= 0),
    reb smallint CHECK (reb >= 0),
    ast smallint CHECK (ast >= 0),
    stl smallint CHECK (stl >= 0),
    blk smallint CHECK (blk >= 0),
    tov smallint CHECK (tov >= 0),
    pf smallint CHECK (pf >= 0),
    extra jsonb NOT NULL DEFAULT '{}',
    PRIMARY KEY (game_id, side),
    CHECK (fgm <= fga), CHECK (tpm <= tpa), CHECK (ftm <= fta), CHECK (tpm <= fgm), CHECK (tpa <= fga),
    CHECK (oreb <= reb), CHECK (dreb <= reb)
);

-- +goose Down
DROP TABLE game_team_stats;
DROP TABLE player_game_stats;
DROP TABLE game_participants;
DROP TABLE games;
