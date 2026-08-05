#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
OUTPUT_DIR=${OUTPUT_DIR:-"$ROOT_DIR/build/package"}
PYTHON=${PYTHON:-python3}
GOPY=${GOPY:-gopy}
VERSION=${VERSION:-0.1.0}
NATIVE_DIR="$OUTPUT_DIR/tdx_py"

# gopy forwards the selected interpreter's trusted LDSHARED flags into cgo.
# Go rejects these two complete argument shapes unless explicitly allowed.
export CGO_LDFLAGS_ALLOW=${CGO_LDFLAGS_ALLOW:-'^(-Wl,.*|-fwrapv)$'}

command -v go >/dev/null
command -v "$GOPY" >/dev/null
"$PYTHON" -c 'import pybindgen'
mkdir -p "$NATIVE_DIR"

# The generated cgo bridge is its own module. It references this repository
# locally. The generated module must repeat the fork replacement because Go
# only applies replace directives from the main module.
(
  cd "$NATIVE_DIR"
  if [[ ! -f go.mod ]]; then
    go mod init github.com/lyj0309/tdx-py-bindings
  fi
  go mod edit -go=1.23
  go mod edit -require=github.com/go-python/gopy@v0.4.10
  go mod edit -require=github.com/lyj0309/tdx-py@v0.0.0
  go mod edit -replace="github.com/lyj0309/tdx-py=$ROOT_DIR"
  go mod edit -replace="github.com/injoyai/tdx=github.com/lyj0309/tdx@v0.0.85"
)

cd "$ROOT_DIR"
"$GOPY" pkg \
  -output "$OUTPUT_DIR" \
  -vm "$PYTHON" \
  -name tdx_py \
  -dynamic-link \
  -rename \
  -version "$VERSION" \
  -author lyj0309 \
  -url https://github.com/lyj0309/tdx-py \
  -desc "Python 通达信 SDK" \
  github.com/lyj0309/tdx-py/api

cp "$ROOT_DIR/python-package/README.md" "$OUTPUT_DIR/README.md"
cp "$ROOT_DIR/python-package/setup.py" "$OUTPUT_DIR/setup.py"
cp "$ROOT_DIR/python-package/__init__.py" "$OUTPUT_DIR/tdx_py/__init__.py"
cp "$ROOT_DIR/python-package/__init__.pyi" "$OUTPUT_DIR/tdx_py/__init__.pyi"
cp "$ROOT_DIR/python-package/models.py" "$OUTPUT_DIR/tdx_py/models.py"
cp "$ROOT_DIR/python-package/api.pyi" "$OUTPUT_DIR/tdx_py/api.pyi"
cp "$ROOT_DIR/python-package/py.typed" "$OUTPUT_DIR/tdx_py/py.typed"

(
  cd "$OUTPUT_DIR"
  export TDX_PY_VERSION="$VERSION"
  "$PYTHON" setup.py bdist_wheel
)
