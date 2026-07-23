#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
VERSION=${VERSION:-0.1.0}
PACKAGE_DIR=${OUTPUT_DIR:-"$ROOT_DIR/build/package"}
PYTHONS=${PYTHONS:-"/opt/python/cp312-cp312/bin/python /opt/python/cp313-cp313/bin/python /opt/python/cp314-cp314/bin/python"}

rm -rf "$PACKAGE_DIR/wheelhouse"
mkdir -p "$PACKAGE_DIR/wheelhouse"

for PYTHON in $PYTHONS; do
  py_name=$(basename "$(dirname "$(dirname "$PYTHON")")")
  output="$PACKAGE_DIR/$py_name"
  rm -rf "$output"
  export PYTHON VERSION
  OUTPUT_DIR="$output" "$ROOT_DIR/scripts/build-wheel.sh"

  wheels=("$output/dist/tdx_python-$VERSION-"*.whl)
  if [[ ${#wheels[@]} -ne 1 || ! -f "${wheels[0]}" ]]; then
    printf 'Expected exactly one wheel for %s, version %s\n' "$PYTHON" "$VERSION" >&2
    exit 1
  fi

  OUTPUT_DIR="$PACKAGE_DIR/wheelhouse" \
    "$ROOT_DIR/scripts/repair-wheel.sh" "${wheels[0]}" manylinux_2_28_x86_64

  wheel_name=$(basename "${wheels[0]}")
  wheel_base=${wheel_name%.whl}
  IFS=- read -r wheel_dist wheel_version wheel_python wheel_abi _ <<< "$wheel_base"
  repaired=("$PACKAGE_DIR/wheelhouse/${wheel_dist}-${wheel_version}-${wheel_python}-${wheel_abi}-"*.whl)
  if [[ ${#repaired[@]} -ne 1 || ! -f "${repaired[0]}" ]]; then
    printf 'Expected one repaired wheel for %s, version %s\n' "$PYTHON" "$VERSION" >&2
    exit 1
  fi

  test_env=$(mktemp -d /tmp/tdx-py-test.XXXXXX)
  "$PYTHON" -m venv "$test_env"
  "$test_env/bin/python" -m pip install --no-index "${repaired[0]}"
  "$test_env/bin/python" "$ROOT_DIR/scripts/smoke-test.py"
done
