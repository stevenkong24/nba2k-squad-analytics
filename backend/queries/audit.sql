-- name: InsertAuditEntry :exec
INSERT INTO audit_log (squad_id, entity_type, entity_id, action, before, after, reason)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: ListAuditEntries :many
SELECT * FROM audit_log WHERE entity_type = $1 AND entity_id = $2 ORDER BY created_at, id;
