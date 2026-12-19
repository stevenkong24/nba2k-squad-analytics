#!/bin/bash
# Writes one archive with a database dump and every uploaded screenshot. Run it with: make backup
set -euo pipefail
umask 077
pg=${PG_EXEC:-docker compose exec -T postgres}
dir=${BACKUP_DIR:-data/backups}
mkdir -p "$dir"
work=$(mktemp -d "$dir/.incomplete-XXXXXX") # gets its real name only when everything is in it
trap 'rm -rf "$work"' EXIT

# The dump comes first: a screenshot is stored before its row, so the files always cover the rows.
$pg pg_dump -U "$POSTGRES_USER" -Fc "$POSTGRES_DB" > "$work/database.dump"
mkdir "$work/uploads"
if [ -d "$UPLOAD_DIR" ]; then
  find "$UPLOAD_DIR" -maxdepth 1 -type f ! -name 'incoming-*' -exec cp -p -t "$work/uploads" {} +
fi
$pg pg_restore --list < "$work/database.dump" > /dev/null # the dump can be read back
tar -cf "$work/archive" -C "$work" database.dump uploads
sync "$work/archive"
out="$dir/nba2k-$(date +%Y%m%d-%H%M%S).tar"
mv -n "$work/archive" "$out"
[ ! -e "$work/archive" ] || { echo "$out already exists" >&2; exit 1; }
echo "Saved $out with $(find "$work/uploads" -type f | wc -l) screenshots"
