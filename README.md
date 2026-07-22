# tdx-python

一个 Python 通达信 SDK，可用于连接通达信行情服务器，获取实时行情、个股 K 线和
指数 K 线数据。

## 环境要求

当前发布包支持：

- Python 3.12
- Linux x86_64
- `manylinux1`、`manylinux_2_5` 和 `manylinux_2_28`

macOS、Windows、ARM64 和其他 Python 版本暂未发布预编译包。

## 安装

```bash
pip install tdx-python
```

## 使用

### 连接行情服务器

```python
from tdx_py import api

# 地址留空时，SDK 会从内置服务器列表中自动选择可用节点。
# timeout_ms 单位为毫秒；redial=True 表示断线后自动重连。
client = api.dial("", 5000, True)

try:
    quotes = client.get_quote(["sz000001", "sh600519"])
    for quote in quotes:
        print(quote.code, quote.kline.close / 1000)
finally:
    client.close()
```

也可以指定自己的通达信行情服务器：

```python
client = api.dial("127.0.0.1:7709", 5000, True)
```

证券代码使用市场前缀：深圳为 `sz`，上海为 `sh`，例如 `sz000001`、
`sh600519` 和 `sh000001`。

### 获取实时行情

```python
quotes = client.get_quote(["sz000001", "sh600519"])

for quote in quotes:
    print("市场：", quote.exchange)
    print("代码：", quote.code)
    print("时间：", quote.server_time)
    print("最新价：", quote.kline.close / 1000)
    print("成交量：", quote.kline.volume)

    for level in quote.buy_levels:
        print("买盘：", level.price / 1000, level.number)

    for level in quote.sell_levels:
        print("卖盘：", level.price / 1000, level.number)
```

价格字段使用整数保存，单位为人民币千分之一元；除以 `1000` 即可得到以元为单位
的价格。

### 获取 K 线

```python
# category=9 表示日 K 线；从第 0 条开始获取 100 条。
page = client.get_kline(9, "sh600519", 0, 100)

print("返回条数：", page.count)
for item in page.list:
    print(
        item.time,
        item.open / 1000,
        item.high / 1000,
        item.low / 1000,
        item.close / 1000,
        item.volume,
    )
```

`category` 支持以下周期：

| 值 | 周期 |
| --- | --- |
| `0` | 5 分钟 |
| `1` | 15 分钟 |
| `2` | 30 分钟 |
| `3` | 60 分钟 |
| `4` | 日 K 线（另一种协议格式） |
| `5` | 周 K 线 |
| `6` | 月 K 线 |
| `7` | 1 分钟 |
| `8` | 1 分钟（另一种协议格式） |
| `9` | 日 K 线 |
| `10` | 季 K 线 |
| `11` | 年 K 线 |

单次最多获取 800 条，`start` 的范围是 0 到 65535。获取该周期的全部可用数据：

```python
page = client.get_kline_all(9, "sh600519")
```

### 获取指数 K 线

指数 K 线的参数和返回值与个股 K 线相同：

```python
# 上证指数日 K 线
page = client.get_index(9, "sh000001", 0, 100)

# 获取全部可用记录
all_rows = client.get_index_all(9, "sh000001")
```

### 异常处理

连接失败、参数错误或请求失败时会抛出 `RuntimeError`：

```python
try:
    client = api.dial("", 5000, True)
    page = client.get_kline(9, "sh600519", 0, 100)
except RuntimeError as error:
    print("通达信请求失败：", error)
finally:
    if "client" in locals():
        client.close()
```

## API 一览

| API | 说明 |
| --- | --- |
| `api.dial(address, timeout_ms, redial)` | 连接行情服务器；地址留空时自动选择节点 |
| `client.get_quote(codes)` | 批量获取实时行情 |
| `client.get_kline(category, code, start, count)` | 分页获取个股 K 线 |
| `client.get_kline_all(category, code)` | 获取全部可用个股 K 线 |
| `client.get_index(category, code, start, count)` | 分页获取指数 K 线 |
| `client.get_index_all(category, code)` | 获取全部可用指数 K 线 |
| `client.close()` | 关闭连接，可重复调用 |

## 实现说明

SDK 底层复用 [`injoyai/tdx`](https://github.com/injoyai/tdx) 的 Go 实现，本仓库维护
Python 接口层、绑定生成代码和发布流程，不复制其核心源码。

## 本地开发

本地构建需要 Go 1.23、Python 3.12 开发头文件、`gopy v0.4.10` 和
`goimports v0.16.0`。

```bash
python3 -m venv .venv
.venv/bin/python -m pip install -r requirements-build.txt
GOBIN="$HOME/go/bin" go install github.com/go-python/gopy@v0.4.10
GOBIN="$HOME/go/bin" go install golang.org/x/tools/cmd/goimports@v0.16.0
PATH="$HOME/go/bin:$PATH" PYTHON="$PWD/.venv/bin/python" scripts/build-wheel.sh
```

需要构建可发布的 Linux wheel 时，使用仓库固定的 manylinux 镜像：

```bash
docker build -f packaging/manylinux.Dockerfile -t tdx-py-manylinux .
docker run --rm -e VERSION=0.1.0 -v "$PWD:/project" tdx-py-manylinux
```

修复平台标签后的 wheel 位于 `build/package/wheelhouse/`。

## 发布

推送 `v*` 标签后，GitHub Actions 会自动完成 manylinux 构建、平台标签修复、安装
测试、元数据校验和 PyPI 发布。PyPI 认证使用 Trusted Publishing，GitHub 仓库中
不保存 PyPI API Token。

Trusted Publisher 配置：

- PyPI 项目：`tdx-python`
- GitHub 所有者：`lyj0309`
- GitHub 仓库：`tdx-py`
- Workflow：`release.yml`
- Environment：`pypi`

发布新版本：

```bash
git tag v0.1.1
git push origin v0.1.1
```
