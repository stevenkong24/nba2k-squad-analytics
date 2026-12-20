#!/bin/bash
# Publishes a read-only, encrypted copy of the statistics on GitHub Pages. Run it with: make publish
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."
# Read here because make cuts a value off at a # sign.
SITE_PASSWORD=$(sed -n 's/^SITE_PASSWORD=//p' .env)
export SITE_PASSWORD
[ -n "$SITE_PASSWORD" ] || { echo "Set SITE_PASSWORD in .env" >&2; exit 1; }
origin=$(git remote get-url origin)
repo=$(basename "$origin" .git) owner=$(basename "$(dirname "${origin/://}")")

work=$(mktemp -d)
server=
cleanup() {
  [ -z "$server" ] || { kill "$server" 2> /dev/null && wait "$server"; } || true
  rm -rf "$work"
}
trap cleanup EXIT

(cd backend && go build -o "$work/server" ./cmd/server)
address=127.0.0.1:8082 # not the development or test port
HTTP_ADDR=$address "$work/server" > "$work/log" 2>&1 &
server=$!
for _ in $(seq 50); do
  kill -0 "$server" 2> /dev/null || { cat "$work/log" >&2; exit 1; }
  curl -fs "http://$address/api/v1/health" > /dev/null && break
  sleep 0.2
done

site=$work/site
cd frontend
npx tsc --noEmit
npx vite build --mode published --base "/$repo/" --outDir "$site" --emptyOutDir --logLevel warn
npx vite build --ssr publish/export.ts --outDir "$work/export" --emptyOutDir --logLevel warn # not every Node runs TypeScript
API=http://$address OUT=$site/data.bin node "$work"/export/export.*
cd ..
cp "$site/index.html" "$site/404.html" # GitHub answers every other address with this page, and the app reads the address
touch "$site/.nojekyll"
if [ -n "${SITE_DIR:-}" ]; then # only look at it, do not publish
  mkdir -p "$SITE_DIR" && cp -r "$site/." "$SITE_DIR/"
  echo "Saved in $SITE_DIR, not published"
  exit
fi

# The branch gh-pages has one commit that replaces the last one, so old copies do not pile up. The name and address are those of this repository.
name=$(git config user.name) email=$(git config user.email)
git -C "$site" init -q -b gh-pages
git -C "$site" add -A
git -C "$site" -c user.name="$name" -c user.email="$email" commit -q -m "Publish"
git -C "$site" push -q --force "$origin" gh-pages
echo "Published to https://$owner.github.io/$repo/ (GitHub needs a minute or two)"
