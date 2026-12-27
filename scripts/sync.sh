#!/bin/bash
# Combines the data of two computers through a private repository. Run it with: make sync
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."
# Read here because make cuts a value off at a # sign.
setting() { sed -n "s/^$1=//p" .env; }
SYNC_REPO=$(setting SYNC_REPO) SYNC_PASSWORD=$(setting SYNC_PASSWORD)
export SYNC_REPO SYNC_PASSWORD SYNC_DIR=${SYNC_DIR:-$PWD/data/sync}
if [ -z "$SYNC_REPO" ] || [ -z "$SYNC_PASSWORD" ]; then
  echo "Set SYNC_REPO and SYNC_PASSWORD in .env. The README says how, under 'Use two computers'" >&2
  exit 1
fi
scripts/backup.sh
cd backend
go run ./cmd/maintain sync
