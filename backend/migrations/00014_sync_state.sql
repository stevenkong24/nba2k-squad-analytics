-- +goose Up
-- The version in the private repository that this database already contains. See docs/architecture.md, "Sync".
CREATE TABLE sync_state (
    only_row boolean PRIMARY KEY DEFAULT true CHECK (only_row),
    commit_id text NOT NULL CHECK (commit_id ~ '^[0-9a-f]{40,64}$'),
    synced_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE sync_state;
