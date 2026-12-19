-- +goose Up
CREATE TABLE game_editions (
    code text PRIMARY KEY,
    name text NOT NULL
);
INSERT INTO game_editions (code, name) VALUES ('nba2k27', 'NBA 2K27');

-- +goose Down
DROP TABLE game_editions;
