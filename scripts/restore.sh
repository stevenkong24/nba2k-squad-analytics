#!/bin/bash
# Restores an archive of backup.sh into an empty database and an empty upload folder. Run it with: make restore FILE=...
set -euo pipefail
umask 077
file=${1:-}
[ -f "$file" ] || { echo "Name the backup: make restore FILE=data/backups/nba2k-....tar" >&2; exit 1; }
pg=${PG_EXEC:-docker compose exec -T postgres}

tables=$($pg psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -XAtc "SELECT count(*) FROM pg_tables WHERE schemaname = 'public'" < /dev/null)
[ "$tables" = 0 ] || { echo "Nothing was restored: the database $POSTGRES_DB is not empty" >&2; exit 1; }
if [ -d "$UPLOAD_DIR" ] && [ -n "$(ls -A "$UPLOAD_DIR")" ]; then
  echo "Nothing was restored: $UPLOAD_DIR is not empty" >&2
  exit 1
fi

mkdir -p "$(dirname "$UPLOAD_DIR")"
work=$(mktemp -d "$(dirname "$UPLOAD_DIR")/.restoring-XXXXXX")
trap 'rm -rf "$work"' EXIT
tar -xf "$file" -C "$work" database.dump uploads
$pg pg_restore -U "$POSTGRES_USER" -d "$POSTGRES_DB" --no-owner --single-transaction --exit-on-error < "$work/database.dump"
[ ! -d "$UPLOAD_DIR" ] || rmdir "$UPLOAD_DIR"
mv "$work/uploads" "$UPLOAD_DIR"
echo "Restored $file. Now run: make migrate && make verify-data"
