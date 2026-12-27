-- name: HasData :one
SELECT (EXISTS (SELECT 1 FROM squads) OR EXISTS (SELECT 1 FROM players) OR EXISTS (SELECT 1 FROM builds)
    OR EXISTS (SELECT 1 FROM ingestions))::boolean;

-- An ingestion whose screenshots and draft are on another computer.
-- name: ImportIngestion :exec
INSERT INTO ingestions (id, squad_id, edition, kind, status, created_at, updated_at) VALUES ($1, $2, $3, $4, 'confirmed', $5, $5);
