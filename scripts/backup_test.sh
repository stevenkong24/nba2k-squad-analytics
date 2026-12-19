#!/bin/bash
# Backs up and restores in databases and folders of its own. Run it with: make test-backup
set -euo pipefail
cd "$(dirname "$0")/.."
export PG_EXEC=${PG_EXEC:-docker compose exec -T postgres}
tmp=$(mktemp -d)
from=nba2k_backup_test_$$ to=nba2k_restore_test_$$
sql() { $PG_EXEC psql -U "$POSTGRES_USER" -d "$1" -XAtq -v ON_ERROR_STOP=1 -c "$2" < /dev/null; }
url() { sed -E "s#/postgres(\?|\$)#/$1\1#" <<< "$TEST_DATABASE_URL"; }
cleanup() {
  for db in $from $to; do sql postgres "DROP DATABASE IF EXISTS $db WITH (FORCE)"; done
  rm -rf "$tmp"
}
trap cleanup EXIT
fail() { echo "FAIL: $1" >&2; exit 1; }
for db in $from $to; do sql postgres "CREATE DATABASE $db"; done

export BACKUP_DIR=$tmp/backups POSTGRES_DB=$from UPLOAD_DIR=$tmp/from
make -s migrate DATABASE_URL="$(url $from)" 2> "$tmp/log" || { cat "$tmp/log"; exit 1; }
mkdir "$UPLOAD_DIR"
printf pixels > "$UPLOAD_DIR/new"
hash=$(sha256sum < "$UPLOAD_DIR/new" | cut -d' ' -f1)
mv "$UPLOAD_DIR/new" "$UPLOAD_DIR/$hash"
printf half > "$UPLOAD_DIR/incoming-1"
sql $from "WITH s AS (INSERT INTO squads (name) VALUES ('Saved') RETURNING id)
  INSERT INTO uploads (squad_id, sha256, mime_type, byte_size) SELECT id, '$hash', 'image/png', 6 FROM s"

scripts/backup.sh
archive=$(ls "$BACKUP_DIR"/*.tar)
[ "$(tar -tf "$archive" | sort | tr '\n' ' ')" = "database.dump uploads/ uploads/$hash " ] || fail "the archive holds something else"

# A backup that breaks off leaves nothing behind.
if PG_EXEC=false scripts/backup.sh 2> /dev/null; then fail "a broken backup succeeded"; fi
[ "$(ls -A "$BACKUP_DIR" | wc -l)" = 1 ] || fail "a broken backup left files"

if scripts/restore.sh "$archive" 2> /dev/null; then fail "restored over a database with data"; fi
if POSTGRES_DB=$to scripts/restore.sh "$archive" 2> /dev/null; then fail "restored over a folder with files"; fi
[ "$(sql $to "SELECT count(*) FROM pg_tables WHERE schemaname = 'public'")" = 0 ] || fail "a refused restore changed the database"

POSTGRES_DB=$to UPLOAD_DIR=$tmp/to scripts/restore.sh "$archive"
[ "$(sql $to "SELECT name FROM squads")" = Saved ] || fail "the squad is missing"
make -s verify-data DATABASE_URL="$(url $to)" UPLOAD_DIR="$tmp/to" > "$tmp/log" || { cat "$tmp/log"; exit 1; }
grep -q "1 original screenshots checked, 0 problems" "$tmp/log" || fail "the screenshot was not checked"
echo "Backup and restore work"
