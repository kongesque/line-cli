#!/usr/bin/env sh
# Build the documentation site into site/public.
#
#   ./build.sh          build once (docs, command reference, search index)
#   ./build.sh serve    regenerate content, then run the Hugo dev server
#
# Environment:
#   HUGO        Hugo binary (default: hugo). Install the pinned version with
#               go install github.com/gohugoio/hugo@v0.170.1
#   LINE_BIN    a built line binary; built from ../cmd/line when unset
#   STRICT=1    fail on unresolved links or drifting translations
#   BASE_URL    override the site's base URL (Hugo --baseURL)
set -eu

cd "$(dirname "$0")"
HUGO=${HUGO:-hugo}
PAGEFIND_VERSION=1.6.0

if [ -z "${LINE_BIN:-}" ]; then
  mkdir -p .build
  (cd .. && go build -o site/.build/line ./cmd/line)
  LINE_BIN=.build/line
fi

strict=""
[ "${STRICT:-}" = 1 ] && strict="-strict"
go run ./cmd/docsync -repo .. -out . -line "$LINE_BIN" $strict

base=""
[ -n "${BASE_URL:-}" ] && base="--baseURL=$BASE_URL"

if [ "${1:-}" = serve ]; then
  exec "$HUGO" server $base
fi

rm -rf public
"$HUGO" --gc --minify $base

if python3 -c 'import pagefind' 2>/dev/null; then
  python3 -m pagefind --site public
elif command -v uvx >/dev/null 2>&1; then
  uvx --from "pagefind[extended]==$PAGEFIND_VERSION" python -I -m pagefind --site public
else
  echo "build.sh: Pagefind not found; the site was built without search." >&2
  echo "          pip install 'pagefind[extended]==$PAGEFIND_VERSION'" >&2
fi
