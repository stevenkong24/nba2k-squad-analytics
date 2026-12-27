#!/bin/bash
# Loads the encrypted copy on GitHub Pages into an empty database. Run it with: make import-published
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."
# Read here because make cuts a value off at a # sign.
SITE_PASSWORD=$(sed -n 's/^SITE_PASSWORD=//p' .env)
export SITE_PASSWORD
[ -n "$SITE_PASSWORD" ] || { echo "Set SITE_PASSWORD in .env to the password of the site" >&2; exit 1; }
origin=$(git remote get-url origin)
repo=$(basename "$origin" .git) owner=$(basename "$(dirname "${origin/://}")")

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
curl -fsS --max-time 120 -o "$work/data.bin" "https://$owner.github.io/$repo/data.bin"
cd backend
go run ./cmd/maintain import-published "$work/data.bin"
