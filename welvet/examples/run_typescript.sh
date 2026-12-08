#!/usr/bin/env bash
# Run book TypeScript / WASM examples (needs Node 18+ and npm).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")" && pwd)"
PKG="@openfluke/welvet@1.1.1"

for slug in 120-typescript-install 121-typescript-train-entity 122-typescript-browser; do
  d="$ROOT/$slug"
  echo "=== $slug ==="
  (cd "$d" && npm install --no-save "$PKG" && npx --yes tsx main.ts)
done
