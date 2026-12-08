#!/usr/bin/env bash
# Run OpenCL book examples (118–120). Needs WELVET_OPENCL_LIBRARY or bundled artifact.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")" && pwd)"
export CGO_ENABLED=1
TAGS="${GOFLAGS:--tags=welvet_opencl}"
for slug in 118-opencl-mount 119-opencl-routing; do
  echo "=== $slug ==="
  (cd "$ROOT/$slug" && go run $TAGS .)
done
