# tdx-python

Python bindings for the Go implementation in
[`github.com/injoyai/tdx`](https://github.com/injoyai/tdx).

```python
from tdx_py import api

client = api.dial("127.0.0.1:7709", 5000, True)
quotes = client.get_quote(["sz000001", "sh600519"])
client.close()
```

Prices are represented as integers in one-thousandth of a CNY, matching the
underlying Go package.
