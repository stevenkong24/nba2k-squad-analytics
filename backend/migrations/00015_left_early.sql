-- +goose Up
-- Why one of our players left before the end: their teammate grade fell to F and they were disconnected, or they fouled out.
ALTER TABLE game_participants
    ADD COLUMN left_early text CHECK (left_early IN ('graded_out', 'fouled_out')),
    ADD CONSTRAINT game_participants_left_early_is_ours CHECK (left_early IS NULL OR (side = 'ours' AND player_id IS NOT NULL));

-- +goose Down
ALTER TABLE game_participants DROP COLUMN left_early;
