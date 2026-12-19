-- +goose Up
CREATE TABLE uploads (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    squad_id uuid NOT NULL REFERENCES squads (id),
    sha256 text NOT NULL CHECK (sha256 ~ '^[0-9a-f]{64}$'),
    mime_type text NOT NULL CHECK (mime_type LIKE 'image/%'),
    byte_size bigint NOT NULL CHECK (byte_size > 0),
    original_filename text,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (squad_id, sha256),
    UNIQUE (id, squad_id)
);

CREATE TABLE ingestions (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    squad_id uuid NOT NULL REFERENCES squads (id),
    edition text NOT NULL REFERENCES game_editions (code),
    kind text NOT NULL CHECK (kind IN ('build', 'game')),
    status text NOT NULL DEFAULT 'extracting'
        CHECK (status IN ('extracting', 'extraction_failed', 'needs_review', 'confirmed', 'discarded')),
    draft jsonb,
    revision integer NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, squad_id)
);
CREATE INDEX ingestions_by_squad ON ingestions (squad_id, created_at DESC, id);

CREATE TABLE ingestion_uploads (
    ingestion_id uuid NOT NULL,
    upload_id uuid NOT NULL,
    squad_id uuid NOT NULL,
    ordinal smallint NOT NULL CHECK (ordinal > 0),
    PRIMARY KEY (ingestion_id, upload_id),
    UNIQUE (ingestion_id, ordinal),
    FOREIGN KEY (ingestion_id, squad_id) REFERENCES ingestions (id, squad_id),
    FOREIGN KEY (upload_id, squad_id) REFERENCES uploads (id, squad_id)
);
CREATE INDEX ingestion_uploads_upload ON ingestion_uploads (upload_id);

CREATE TABLE extractions (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    ingestion_id uuid NOT NULL REFERENCES ingestions (id),
    attempt smallint NOT NULL CHECK (attempt > 0),
    status text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'running', 'succeeded', 'failed')),
    locked_until timestamptz,
    provider text,
    model text,
    prompt_version text,
    raw_response jsonb,
    payload jsonb,
    error text,
    created_at timestamptz NOT NULL DEFAULT now(),
    finished_at timestamptz,
    UNIQUE (ingestion_id, attempt),
    CONSTRAINT extractions_running_has_lease CHECK (status <> 'running' OR locked_until IS NOT NULL),
    CONSTRAINT extractions_success_has_payload CHECK (status <> 'succeeded' OR payload IS NOT NULL),
    CONSTRAINT extractions_failure_has_error CHECK (status <> 'failed' OR error IS NOT NULL),
    CONSTRAINT extractions_finished_at CHECK ((status IN ('succeeded', 'failed')) = (finished_at IS NOT NULL))
);
CREATE UNIQUE INDEX extractions_one_open ON extractions (ingestion_id) WHERE status IN ('queued', 'running');
CREATE INDEX extractions_queue ON extractions (created_at, id) WHERE status IN ('queued', 'running');

-- +goose StatementBegin
CREATE FUNCTION reject_evidence_change() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION '% keeps original evidence and cannot be changed', TG_TABLE_NAME;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER uploads_frozen BEFORE UPDATE OR DELETE ON uploads
    FOR EACH ROW EXECUTE FUNCTION reject_evidence_change();
CREATE TRIGGER extractions_frozen BEFORE UPDATE OR DELETE ON extractions
    FOR EACH ROW WHEN (OLD.status IN ('succeeded', 'failed')) EXECUTE FUNCTION reject_evidence_change();

ALTER TABLE builds ADD CONSTRAINT builds_ingestion FOREIGN KEY (ingestion_id) REFERENCES ingestions (id);

-- +goose Down
ALTER TABLE builds DROP CONSTRAINT builds_ingestion;
DROP TABLE extractions;
DROP TABLE ingestion_uploads;
DROP TABLE ingestions;
DROP TABLE uploads;
DROP FUNCTION reject_evidence_change;
