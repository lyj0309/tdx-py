# tdx-python

一个 Python 通达信 SDK，可用于连接通达信行情服务器，获取实时行情、个股 K 线和
指数 K 线数据。

## 环境要求

当前发布包支持：

- Python 3.12、3.13、3.14
- Linux x86_64（`manylinux1`、`manylinux_2_5` 和 `manylinux_2_28`）
- Windows x86_64
- macOS x86_64 和 Apple Silicon（arm64）

Python 3.11 及更早版本暂未发布预编译包。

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

## API 参考

### 返回值约定

- 实时行情返回 `Quote` 对象序列。
- K 线返回 `KlinePage`，使用 `page.count` 和 `page.list` 读取。
- 其他结构化数据返回带完整字段类型的 `dataclass` 模型，字段名统一为
  `snake_case`。模型可通过 `tdx_py.models` 或 `api` 访问。
- 包内附带 `py.typed` 和类型声明，IDE 与 mypy 可以直接检查参数、返回值和字段。
- 原始文件接口返回 `bytes`。
- 所有网络错误、协议错误和参数错误均抛出 `RuntimeError`。

### 常量

交易所：`api.EXCHANGE_SZ`、`api.EXCHANGE_SH`、`api.EXCHANGE_BJ`。

K 线周期：`api.KLINE_MINUTE`、`api.KLINE_5_MINUTE`、
`api.KLINE_15_MINUTE`、`api.KLINE_30_MINUTE`、`api.KLINE_60_MINUTE`、
`api.KLINE_DAY`、`api.KLINE_WEEK`、`api.KLINE_MONTH`、
`api.KLINE_QUARTER`、`api.KLINE_YEAR`。另有兼容周期
`api.KLINE_DAY_ALT` 和 `api.KLINE_MINUTE_ALT`。

板块文件：`api.BLOCK_INDEX`、`api.BLOCK_CONCEPT`、`api.BLOCK_STYLE`、
`api.BLOCK_INDUSTRY`。

### 连接与配置

| API | 返回值 | 说明 |
| --- | --- | --- |
| `api.dial(address, timeout_ms, redial)` | `Client` | 连接标准行情服务器，地址留空时自动选择节点 |
| `api.dial_ex_hq(address, timeout_ms, redial)` | `Client` | 连接扩展行情服务器，用于期货、期权、港股、外汇和全球指数 |
| `client.set_timeout(timeout_ms)` | `None` | 修改请求超时时间 |
| `client.close()` | `None` | 关闭连接，可重复调用 |

### 证券代码与实时行情

| API | 返回值 | 说明 |
| --- | --- | --- |
| `client.get_count(exchange)` | `Count` | 获取交易所证券数量 |
| `client.get_code(exchange, start)` | `CodePage` | 分页获取证券代码和名称，每页固定最多 1000 条 |
| `client.get_code_all(exchange)` | `CodePage` | 获取交易所全部证券信息 |
| `client.get_stock_code_all()` | `list[str]` | 获取全部股票代码 |
| `client.get_etf_code_all()` | `list[str]` | 获取全部 ETF 代码 |
| `client.get_index_code_all()` | `list[str]` | 获取全部指数代码 |
| `client.get_quote(codes)` | `Quote` 序列 | 批量获取五档实时行情，支持字符串或字符串序列 |
| `client.get_call_auction(code)` | `CallAuctionPage` | 获取集合竞价数据 |

### 个股 K 线

通用接口：

| API | 返回值 | 说明 |
| --- | --- | --- |
| `client.get_kline(category, code, start, count)` | `KlinePage` | 分页获取指定周期 K 线，单次最多 800 条 |
| `client.get_kline_all(category, code)` | `KlinePage` | 获取指定周期全部可用 K 线 |
| `client.get_kline_until(category, code, since)` | `KlinePage` | 获取到指定起始时间，`since` 支持 `YYYY-MM-DD`、`YYYYMMDD` 或 ISO 时间 |

分页快捷方法：

| API | 周期 |
| --- | --- |
| `client.get_kline_minute(code, start, count)` | 1 分钟 |
| `client.get_kline_5_minute(code, start, count)` | 5 分钟 |
| `client.get_kline_15_minute(code, start, count)` | 15 分钟 |
| `client.get_kline_30_minute(code, start, count)` | 30 分钟 |
| `client.get_kline_60_minute(code, start, count)` | 60 分钟 |
| `client.get_kline_hour(code, start, count)` | 60 分钟别名 |
| `client.get_kline_day(code, start, count)` | 日线 |
| `client.get_kline_week(code, start, count)` | 周线 |
| `client.get_kline_month(code, start, count)` | 月线 |
| `client.get_kline_quarter(code, start, count)` | 季线 |
| `client.get_kline_year(code, start, count)` | 年线 |

全部数据快捷方法：

| API | 周期 |
| --- | --- |
| `client.get_kline_minute_all(code)` | 1 分钟 |
| `client.get_kline_5_minute_all(code)` | 5 分钟 |
| `client.get_kline_15_minute_all(code)` | 15 分钟 |
| `client.get_kline_30_minute_all(code)` | 30 分钟 |
| `client.get_kline_60_minute_all(code)` | 60 分钟 |
| `client.get_kline_hour_all(code)` | 60 分钟别名 |
| `client.get_kline_day_all(code)` | 日线 |
| `client.get_kline_week_all(code)` | 周线 |
| `client.get_kline_month_all(code)` | 月线 |
| `client.get_kline_quarter_all(code)` | 季线 |
| `client.get_kline_year_all(code)` | 年线 |

按时间获取快捷方法：

| API | 周期 |
| --- | --- |
| `client.get_kline_minute_until(code, since)` | 1 分钟 |
| `client.get_kline_minute241_until(code, since)` | 含 09:30 集合竞价的 241 分钟线 |
| `client.get_kline_5_minute_until(code, since)` | 5 分钟 |
| `client.get_kline_15_minute_until(code, since)` | 15 分钟 |
| `client.get_kline_30_minute_until(code, since)` | 30 分钟 |
| `client.get_kline_60_minute_until(code, since)` | 60 分钟 |
| `client.get_kline_hour_until(code, since)` | 60 分钟别名 |
| `client.get_kline_day_until(code, since)` | 日线 |
| `client.get_kline_week_until(code, since)` | 周线 |
| `client.get_kline_month_until(code, since)` | 月线 |
| `client.get_kline_quarter_until(code, since)` | 季线 |
| `client.get_kline_year_until(code, since)` | 年线 |

### 指数 K 线

| API | 返回值 | 说明 |
| --- | --- | --- |
| `client.get_index(category, code, start, count)` | `KlinePage` | 分页获取指定周期指数 K 线 |
| `client.get_index_all(category, code)` | `KlinePage` | 获取指定周期全部指数 K 线 |
| `client.get_index_until(category, code, since)` | `KlinePage` | 获取到指定起始时间 |
| `client.get_index_minute(code, start, count)` | `KlinePage` | 1 分钟指数 K 线 |
| `client.get_index_5_minute(code, start, count)` | `KlinePage` | 5 分钟指数 K 线 |
| `client.get_index_15_minute(code, start, count)` | `KlinePage` | 15 分钟指数 K 线 |
| `client.get_index_30_minute(code, start, count)` | `KlinePage` | 30 分钟指数 K 线 |
| `client.get_index_60_minute(code, start, count)` | `KlinePage` | 60 分钟指数 K 线 |
| `client.get_index_day(code, start, count)` | `KlinePage` | 日线指数 K 线 |
| `client.get_index_minute_all(code)` | `KlinePage` | 全部 1 分钟指数 K 线 |
| `client.get_index_5_minute_all(code)` | `KlinePage` | 全部 5 分钟指数 K 线 |
| `client.get_index_15_minute_all(code)` | `KlinePage` | 全部 15 分钟指数 K 线 |
| `client.get_index_30_minute_all(code)` | `KlinePage` | 全部 30 分钟指数 K 线 |
| `client.get_index_60_minute_all(code)` | `KlinePage` | 全部 60 分钟指数 K 线 |
| `client.get_index_day_all(code)` | `KlinePage` | 全部日线指数 K 线 |
| `client.get_index_week_all(code)` | `KlinePage` | 全部周线指数 K 线 |
| `client.get_index_month_all(code)` | `KlinePage` | 全部月线指数 K 线 |
| `client.get_index_quarter_all(code)` | `KlinePage` | 全部季线指数 K 线 |
| `client.get_index_year_all(code)` | `KlinePage` | 全部年线指数 K 线 |
| `client.get_index_day_until(code, since)` | `KlinePage` | 获取到指定起始时间的日线 |

### 分时与逐笔成交

日期参数使用 `YYYYMMDD`。

| API | 返回值 | 说明 |
| --- | --- | --- |
| `client.get_minute(code)` | `MinutePage` | 获取当日分时数据 |
| `client.get_history_minute(date, code)` | `MinutePage` | 获取指定日期分时数据 |
| `client.get_trade(code, start, count)` | `TradePage` | 分页获取当日逐笔成交，单次最多 1800 条 |
| `client.get_minute_trade(code, start, count)` | `TradePage` | `get_trade` 的完整名称 |
| `client.get_trade_all(code)` | `TradePage` | 获取当日全部逐笔成交 |
| `client.get_minute_trade_all(code)` | `TradePage` | `get_trade_all` 的完整名称 |
| `client.get_history_trade(date, code, start, count)` | `TradePage` | 分页获取历史逐笔成交，单次最多 2000 条 |
| `client.get_history_minute_trade(date, code, start, count)` | `TradePage` | `get_history_trade` 的完整名称 |
| `client.get_history_trade_day(date, code)` | `TradePage` | 获取指定日期全部逐笔成交 |
| `client.get_history_minute_trade_day(date, code)` | `TradePage` | `get_history_trade_day` 的完整名称 |
| `client.get_history_trade_full(code)` | `list[Trade]` | 获取上市以来全部逐笔成交，数据量和请求次数很大 |
| `client.get_history_trade_before(code, before)` | `list[Trade]` | 获取指定日期之前的历史逐笔成交 |

### 除权除息、F10 与财务

| API | 返回值 | 说明 |
| --- | --- | --- |
| `client.get_gbbq(code)` | `GbbqPage` | 获取单个证券除权除息数据 |
| `client.get_gbbq_all()` | `GbbqCollection` | 获取全部股票除权除息数据，请求次数很多 |
| `client.get_company_category(exchange, code)` | `list[CompanyCategory]` | 获取 F10 分类目录 |
| `client.get_company_content(exchange, code, filename, start, length)` | `str` | 获取 F10 分类文本内容 |
| `client.get_finance_info(exchange, code)` | `FinanceInfo` | 获取财务和基本面信息 |

### 板块与服务器文件

| API | 返回值 | 说明 |
| --- | --- | --- |
| `client.get_block_file_raw(file)` | `bytes` | 下载板块或配置文件原始内容 |
| `client.get_block_data(file)` | `list[Block]` | 下载并解析板块成分 |
| `client.get_block_data_with_index(file)` | `list[Block]` | 解析板块成分并回填板块指数代码 |
| `client.get_report_file(file)` | `bytes` | 下载服务器报表文件 |
| `client.get_zhb_files()` | `ZHBFiles` | 下载并解压板块配置总包 |
| `client.get_tdx_zs()` | `list[TdxZs]` | 获取板块名称与指数代码映射 |
| `client.get_tdx_bk()` | `list[TdxBk]` | 获取概念板块简称与全称 |
| `client.get_tdx_stat()` | `list[TdxStat]` | 获取全市场综合统计指标 |
| `client.get_tdx_stat2()` | `list[TdxStat2]` | 获取资金流向与板块归属 |
| `client.get_xgsg()` | `list[TdxXgsg]` | 获取新股申购列表 |
| `client.get_sp_block()` | `list[SpBlock]` | 获取大型专业板块成分 |
| `client.get_tdx_hy()` | `list[TdxHy]` | 获取股票行业归属 |

### 扩展行情

以下方法必须使用 `api.dial_ex_hq()` 创建的客户端，适用于期货、期权、港股、
外汇和全球指数。日期使用 `YYYYMMDD` 整数。

| API | 返回值 | 说明 |
| --- | --- | --- |
| `client.ex_markets()` | `list[ExMarket]` | 获取扩展市场代码表 |
| `client.ex_count()` | `int` | 获取全部扩展品种数量 |
| `client.ex_instruments(start, count)` | `list[ExInstrument]` | 分页获取扩展品种列表 |
| `client.ex_quote(market, code)` | `ExQuote` | 获取单品种五档行情 |
| `client.ex_quote_list(market, category, start, count)` | `list[ExQuoteListItem]` | 获取批量行情，`category=2` 为港股、`3` 为期货 |
| `client.ex_bars(category, market, code, start, count)` | `list[ExKline]` | 获取扩展品种 K 线 |
| `client.ex_minute(market, code)` | `list[ExMinuteTick]` | 获取当日分时 |
| `client.ex_hist_minute(market, code, date)` | `list[ExMinuteTick]` | 获取历史分时 |
| `client.ex_trade(market, code, start, count)` | `list[ExTradeTick]` | 获取当日分笔成交 |
| `client.ex_hist_trade(market, code, date, start, count)` | `list[ExTradeTick]` | 获取历史分笔成交 |
| `client.ex_bars_range(market, code, date, date2)` | `list[ExRangeKline]` | 获取日期区间内的历史 K 线 |

## 实现说明

SDK 底层复用 [`lyj0309/tdx`](https://github.com/lyj0309/tdx) 的 Go 实现，本仓库维护
Python 接口层、绑定生成代码和发布流程，不复制其核心源码。Go 依赖固定到已测试的
tag，并通过 `replace` 直接引用 fork。

## 本地开发

本地构建需要 Go 1.23、Python 3.12+ 开发头文件、`gopy v0.4.10` 和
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
docker run --rm -e VERSION=0.1.6 -v "$PWD:/project" tdx-py-manylinux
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
git tag v0.1.6
git push origin v0.1.6
```
