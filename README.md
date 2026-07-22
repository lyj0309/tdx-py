# tdx-python

`tdx-python` provides Python bindings for
[`github.com/injoyai/tdx`](https://github.com/injoyai/tdx). The protocol,
networking, and market-data implementation remain in the upstream Go module;
this repository contains only a Python-safe Go facade and the binding build.

```text
Python: tdx_py.api
        |
        v
Go facade: github.com/lyj0309/tdx-py/api
        |
        v
Go dependency: github.com/injoyai/tdx v0.0.84
```

## Install

```bash
pip install tdx-python
```

```python
from tdx_py import api

client = api.dial("127.0.0.1:7709", 5000, True)
quotes = client.get_quote(["sz000001", "sh600519"])
client.close()
```

Prices use one-thousandth of a CNY, matching the upstream Go package.

## Development

The local build requires Go 1.23, Python 3.12 development headers,
`gopy v0.4.10`, and `goimports v0.16.0`.

```bash
python3 -m venv .venv
.venv/bin/python -m pip install -r requirements-build.txt
GOBIN="$HOME/go/bin" go install github.com/go-python/gopy@v0.4.10
GOBIN="$HOME/go/bin" go install golang.org/x/tools/cmd/goimports@v0.16.0
PATH="$HOME/go/bin:$PATH" PYTHON="$PWD/.venv/bin/python" scripts/build-wheel.sh
```

For the publishable Linux wheel, use the pinned manylinux image:

```bash
docker build -f packaging/manylinux.Dockerfile -t tdx-py-manylinux .
docker run --rm -e VERSION=0.1.0 -v "$PWD:/project" tdx-py-manylinux
```

The repaired wheel is written to `build/package/wheelhouse/`.

## Release

The release workflow builds, repairs, installs, smoke-tests, and publishes the
wheel when a `v*` tag is pushed. PyPI authentication uses Trusted Publishing;
no API token is stored in GitHub.

Configure a PyPI pending trusted publisher with:

- PyPI project: `tdx-python`
- GitHub owner: `lyj0309`
- Repository: `tdx-py`
- Workflow: `release.yml`
- Environment: `pypi`

Then publish a version:

```bash
git tag v0.1.0
git push origin v0.1.0
```
