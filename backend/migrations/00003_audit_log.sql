-- +goose Up
CREATE TABLE audit_log (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    squad_id uuid REFERENCES squads (id),
    actor_user_id uuid REFERENCES users (id),
    entity_type text NOT NULL CHECK (entity_type <> ''),
    entity_id uuid NOT NULL,
    action text NOT NULL CHECK (action <> ''),
    before jsonb,
    after jsonb,
    reason text,
    -- Not now(), so entries written in one transaction keep their order.
    created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX audit_log_entity ON audit_log (entity_type, entity_id, created_at, id);

-- +goose StatementBegin
CREATE FUNCTION audit_log_reject_change() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'audit_log is append-only';
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER audit_log_append_only BEFORE UPDATE OR DELETE OR TRUNCATE ON audit_log
    FOR EACH STATEMENT EXECUTE FUNCTION audit_log_reject_change();

-- +goose Down
DROP TABLE audit_log;
DROP FUNCTION audit_log_reject_change;
