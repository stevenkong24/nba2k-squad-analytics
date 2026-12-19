package dbtest

import (
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func addSquad(t *testing.T, pool *pgxpool.Pool, name string) string {
	t.Helper()
	return insertID(t, pool, "INSERT INTO squads (name) VALUES ($1)", name)
}

func addIngestion(t *testing.T, pool *pgxpool.Pool, squad string) string {
	t.Helper()
	return insertID(t, pool, "INSERT INTO ingestions (squad_id, edition, kind) VALUES ($1, 'nba2k27', 'game')", squad)
}

func TestIngestionConstraints(t *testing.T) {
	t.Parallel()
	pool := New(t)
	const (
		addUpload = "INSERT INTO uploads (squad_id, sha256, mime_type, byte_size) VALUES ($1, $2, 'image/png', 10)"
		attach    = "INSERT INTO ingestion_uploads (ingestion_id, upload_id, squad_id, ordinal) VALUES ($1, $2, $3, $4)"
		extract   = "INSERT INTO extractions (ingestion_id, attempt) VALUES ($1, $2)"
	)
	hash := fmt.Sprintf("%064d", 1)
	a, b := addSquad(t, pool, "A"), addSquad(t, pool, "B")
	uploadA, uploadB := insertID(t, pool, addUpload, a, hash), insertID(t, pool, addUpload, b, hash)
	rejects(t, pool, uniqueViolation, addUpload, a, hash)
	rejects(t, pool, checkViolation, addUpload, a, "../../etc/passwd")
	rejects(t, pool, raised, "UPDATE uploads SET mime_type = 'image/jpeg' WHERE id = $1", uploadA)

	ingestion := addIngestion(t, pool, a)
	exec(t, pool, attach, ingestion, uploadA, a, 1)
	rejects(t, pool, foreignKeyViolation, attach, ingestion, uploadB, a, 2)
	rejects(t, pool, foreignKeyViolation, attach, ingestion, uploadB, b, 2)

	first := insertID(t, pool, extract, ingestion, 1)
	rejects(t, pool, uniqueViolation, extract, ingestion, 2)
	rejects(t, pool, checkViolation, "UPDATE extractions SET status = 'running' WHERE id = $1", first)
	exec(t, pool, "UPDATE extractions SET status = 'running', locked_until = now() WHERE id = $1", first)
	rejects(t, pool, checkViolation, "UPDATE extractions SET status = 'succeeded', finished_at = now() WHERE id = $1", first)
	rejects(t, pool, checkViolation, "UPDATE extractions SET status = 'failed', finished_at = now() WHERE id = $1", first)
	exec(t, pool, "UPDATE extractions SET status = 'succeeded', finished_at = now(), payload = '{}' WHERE id = $1", first)
	rejects(t, pool, raised, "UPDATE extractions SET payload = '[]' WHERE id = $1", first)
	rejects(t, pool, raised, "DELETE FROM extractions WHERE id = $1", first)
	exec(t, pool, extract, ingestion, 2)

	player := addPlayer(t, pool, "One")
	build := addBuild(t, pool, player, "Sniper", "SG")
	rejects(t, pool, foreignKeyViolation, "UPDATE builds SET ingestion_id = uuidv7() WHERE id = $1", build)
	exec(t, pool, "UPDATE builds SET ingestion_id = $1 WHERE id = $2", ingestion, build)
}
