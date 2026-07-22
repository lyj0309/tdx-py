#!/usr/bin/env bash
set -euo pipefail

if [[ $# -lt 1 || $# -gt 2 ]]; then
  printf 'Usage: %s WHEEL [MANYLINUX_PLATFORM]\n' "$0" >&2
  exit 2
fi

PYTHON=${PYTHON:-python3}
WHEEL=$1
PLATFORM=${2:-manylinux_2_28_x86_64}
OUTPUT_DIR=${OUTPUT_DIR:-"$(dirname "$WHEEL")/../wheelhouse"}

mkdir -p "$OUTPUT_DIR"
"$PYTHON" -m auditwheel show "$WHEEL"
"$PYTHON" -m auditwheel repair --plat "$PLATFORM" -w "$OUTPUT_DIR" "$WHEEL"
