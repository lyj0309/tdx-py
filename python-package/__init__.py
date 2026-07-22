import base64
import json
import re
from collections.abc import Iterable

from . import api, go, models


_generated_get_quote = api.Client.get_quote


def _get_quote(client: api.Client, codes: Iterable[str]):
    if isinstance(codes, str):
        codes = [codes]
    if not isinstance(codes, go.Slice_string):
        codes = go.Slice_string(codes)
    return _generated_get_quote(client, codes)


api.Client.get_quote = _get_quote


_typed_methods = {
    "get_count": models.Count,
    "get_code": models.CodePage,
    "get_code_all": models.CodePage,
    "get_stock_code_all": list[str],
    "get_etf_code_all": list[str],
    "get_index_code_all": list[str],
    "get_call_auction": models.CallAuctionPage,
    "get_gbbq": models.GbbqPage,
    "get_company_category": list[models.CompanyCategory],
    "get_company_content": str,
    "get_finance_info": models.FinanceInfo,
    "get_block_data": list[models.Block],
    "get_block_data_with_index": list[models.Block],
    "get_tdx_zs": list[models.TdxZs],
    "get_tdx_bk": list[models.TdxBk],
    "get_tdx_stat": list[models.TdxStat],
    "get_tdx_stat2": list[models.TdxStat2],
    "get_xgsg": list[models.TdxXgsg],
    "get_sp_block": list[models.SpBlock],
    "get_tdx_hy": list[models.TdxHy],
    "get_minute": models.MinutePage,
    "get_history_minute": models.MinutePage,
    "get_trade": models.TradePage,
    "get_minute_trade": models.TradePage,
    "get_trade_all": models.TradePage,
    "get_minute_trade_all": models.TradePage,
    "get_history_trade": models.TradePage,
    "get_history_minute_trade": models.TradePage,
    "get_history_trade_day": models.TradePage,
    "get_history_minute_trade_day": models.TradePage,
    "get_history_trade_full": list[models.Trade],
    "get_history_trade_before": list[models.Trade],
    "ex_markets": list[models.ExMarket],
    "ex_count": int,
    "ex_instruments": list[models.ExInstrument],
    "ex_quote": models.ExQuote,
    "ex_quote_list": list[models.ExQuoteListItem],
    "ex_bars": list[models.ExKline],
    "ex_minute": list[models.ExMinuteTick],
    "ex_hist_minute": list[models.ExMinuteTick],
    "ex_trade": list[models.ExTradeTick],
    "ex_hist_trade": list[models.ExTradeTick],
    "ex_bars_range": list[models.ExRangeKline],
}


def _install_typed_method(name: str, result_type) -> None:
    generated = getattr(api.Client, name)

    def method(client, *args):
        value = _python_value(json.loads(generated(client, *args)))
        return models.convert(value, result_type)

    method.__name__ = name
    method.__doc__ = generated.__doc__
    setattr(api.Client, name, method)


def _python_key(value: str) -> str:
    value = re.sub(r"(.)([A-Z][a-z]+)", r"\1_\2", value)
    return re.sub(r"([a-z0-9])([A-Z])", r"\1_\2", value).lower()


def _python_value(value):
    if isinstance(value, dict):
        return {_python_key(key): _python_value(item) for key, item in value.items()}
    if isinstance(value, list):
        return [_python_value(item) for item in value]
    return value


for _method_name, _result_type in _typed_methods.items():
    _install_typed_method(_method_name, _result_type)


_generated_get_gbbq_all = api.Client.get_gbbq_all
_generated_get_block_file_raw = api.Client.get_block_file_raw
_generated_get_report_file = api.Client.get_report_file
_generated_get_zhb_files = api.Client.get_zhb_files


def _decode_bytes(value: str) -> bytes:
    return base64.b64decode(value)


def _block_file_raw(client, file: str) -> bytes:
    return _decode_bytes(json.loads(_generated_get_block_file_raw(client, file)))


def _report_file(client, file: str) -> bytes:
    return _decode_bytes(json.loads(_generated_get_report_file(client, file)))


def _gbbq_all(client) -> models.GbbqCollection:
    value = _python_value(json.loads(_generated_get_gbbq_all(client)))
    return models.GbbqCollection(models.convert(value, dict[str, list[models.Gbbq]]))


def _zhb_files(client) -> models.ZHBFiles:
    value = json.loads(_generated_get_zhb_files(client))
    return models.ZHBFiles({name: _decode_bytes(data) for name, data in value.items()})


api.Client.get_gbbq_all = _gbbq_all
api.Client.get_block_file_raw = _block_file_raw
api.Client.get_report_file = _report_file
api.Client.get_zhb_files = _zhb_files


_kline_categories = {
    "minute": 7,
    "5_minute": 0,
    "15_minute": 1,
    "30_minute": 2,
    "60_minute": 3,
    "hour": 3,
    "day": 9,
    "week": 5,
    "month": 6,
    "quarter": 10,
    "year": 11,
}


def _install_kline_alias(name: str, category: int) -> None:
    def paged(client, code: str, start: int, count: int):
        return client.get_kline(category, code, start, count)

    def all_rows(client, code: str):
        return client.get_kline_all(category, code)

    def until(client, code: str, since: str):
        return client.get_kline_until(category, code, since)

    setattr(api.Client, f"get_kline_{name}", paged)
    setattr(api.Client, f"get_kline_{name}_all", all_rows)
    setattr(api.Client, f"get_kline_{name}_until", until)


for _name, _category in _kline_categories.items():
    _install_kline_alias(_name, _category)


def _install_index_alias(name: str, category: int, paged: bool) -> None:
    if paged:
        def page(client, code: str, start: int, count: int):
            return client.get_index(category, code, start, count)

        setattr(api.Client, f"get_index_{name}", page)

    def all_rows(client, code: str):
        return client.get_index_all(category, code)

    setattr(api.Client, f"get_index_{name}_all", all_rows)


for _name, _category in {
    "minute": 7,
    "5_minute": 0,
    "15_minute": 1,
    "30_minute": 2,
    "60_minute": 3,
    "day": 9,
}.items():
    _install_index_alias(_name, _category, True)

for _name, _category in {"week": 5, "month": 6, "quarter": 10, "year": 11}.items():
    _install_index_alias(_name, _category, False)


def _get_index_day_until(client, code: str, since: str):
    return client.get_index_until(api.KLINE_DAY, code, since)


api.Client.get_index_day_until = _get_index_day_until


api.EXCHANGE_SZ = 0
api.EXCHANGE_SH = 1
api.EXCHANGE_BJ = 2

api.KLINE_5_MINUTE = 0
api.KLINE_15_MINUTE = 1
api.KLINE_30_MINUTE = 2
api.KLINE_60_MINUTE = 3
api.KLINE_DAY_ALT = 4
api.KLINE_WEEK = 5
api.KLINE_MONTH = 6
api.KLINE_MINUTE = 7
api.KLINE_MINUTE_ALT = 8
api.KLINE_DAY = 9
api.KLINE_QUARTER = 10
api.KLINE_YEAR = 11

api.BLOCK_INDEX = "block_zs.dat"
api.BLOCK_CONCEPT = "block_gn.dat"
api.BLOCK_STYLE = "block_fg.dat"
api.BLOCK_INDUSTRY = "block_hy.dat"

for _model_name in (
    "Count", "Code", "CodePage", "CallAuction", "CallAuctionPage",
    "Gbbq", "GbbqPage", "GbbqCollection", "CompanyCategory", "FinanceInfo",
    "Block", "ZHBFiles", "TdxZs", "TdxBk", "TdxStat", "TdxStat2",
    "TdxXgsg", "SpBlock", "TdxHy", "MinutePoint", "MinutePage", "Trade",
    "TradePage", "ExMarket", "ExInstrument", "ExQuote", "ExQuoteListItem",
    "ExKline", "ExMinuteTick", "ExTradeTick", "ExRangeKline",
):
    setattr(api, _model_name, getattr(models, _model_name))


__all__ = ["api", "models"]
