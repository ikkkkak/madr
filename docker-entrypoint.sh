#!/bin/sh
set -eu

# Cloud Run sets PORT automatically. Your app reads HTTP_PORT,
# so we bridge the two for compatibility (always prefer PORT).
if [ -n "${PORT:-}" ]; then
  export HTTP_PORT="$PORT"
fi

exec ./maisonadrar-api

