#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
PYTHON=${PYTHON:-/opt/python/cp312-cp312/bin/python}
VERSION=${VERSION:-0.1.0}
PACKAGE_DIR=${OUTPUT_DIR:-"$ROOT_DIR/build/package"}

export PYTHON VERSION
OUTPUT_DIR="$PACKAGE_DIR" "$ROOT_DIR/scripts/build-wheel.sh"

wheels=("$PACKAGE_DIR/dist/tdx_python-$VERSION-"*.whl)
if [[ ${#wheels[@]} -ne 1 || ! -f "${wheels[0]}" ]]; then
  printf 'Expected exactly one wheel for version %s\n' "$VERSION" >&2
  exit 1
fi

OUTPUT_DIR="$PACKAGE_DIR/wheelhouse" \
  "$ROOT_DIR/scripts/repair-wheel.sh" "${wheels[0]}" manylinux_2_28_x86_64

repaired=("$PACKAGE_DIR/wheelhouse/tdx_python-$VERSION-"*.whl)
if [[ ${#repaired[@]} -ne 1 || ! -f "${repaired[0]}" ]]; then
  printf 'Expected exactly one repaired wheel for version %s\n' "$VERSION" >&2
  exit 1
fi

test_env=$(mktemp -d /tmp/tdx-py-test.XXXXXX)
"$PYTHON" -m venv "$test_env"
"$test_env/bin/python" -m pip install --no-index "${repaired[0]}"
"$test_env/bin/python" "$ROOT_DIR/scripts/smoke-test.py"
