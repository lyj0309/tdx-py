# tdx-python

一个 Python 通达信 SDK，可用于连接通达信行情服务器，获取实时行情、个股 K 线和
指数 K 线数据。

## 安装

```bash
pip install tdx-python
```

当前预编译包支持 Python 3.12 和 Linux x86_64。

## 快速开始

```python
from tdx_py import api

# 地址留空时自动选择可用行情服务器。
client = api.dial("", 5000, True)

try:
    quotes = client.get_quote(["sz000001", "sh600519"])
    for quote in quotes:
        print(quote.code, quote.kline.close / 1000)

    # category=9 表示日 K 线。
    page = client.get_kline(9, "sh600519", 0, 100)
    for item in page.list:
        print(item.time, item.open / 1000, item.close / 1000, item.volume)
finally:
    client.close()
```

证券代码需要市场前缀，例如 `sz000001`、`sh600519`。价格字段使用整数保存，单位为
人民币千分之一元，除以 `1000` 即可得到以元为单位的价格。

## 常用接口

| API | 说明 |
| --- | --- |
| `api.dial(address, timeout_ms, redial)` | 连接行情服务器；地址留空时自动选择节点 |
| `client.get_quote(codes)` | 批量获取实时行情 |
| `client.get_kline(category, code, start, count)` | 分页获取个股 K 线，单次最多 800 条 |
| `client.get_kline_all(category, code)` | 获取全部可用个股 K 线 |
| `client.get_index(category, code, start, count)` | 分页获取指数 K 线 |
| `client.get_index_all(category, code)` | 获取全部可用指数 K 线 |
| `client.close()` | 关闭连接 |

K 线周期常用值：`0` 为 5 分钟、`1` 为 15 分钟、`2` 为 30 分钟、`3` 为
60 分钟、`5` 为周线、`6` 为月线、`7` 为 1 分钟、`9` 为日线、`10` 为季线、
`11` 为年线。

连接失败、参数错误或请求失败时会抛出 `RuntimeError`。完整用法和字段说明请查看
[GitHub README](https://github.com/lyj0309/tdx-py#readme)。

底层协议实现复用 [`injoyai/tdx`](https://github.com/injoyai/tdx)。
