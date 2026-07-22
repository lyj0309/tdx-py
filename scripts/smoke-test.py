from tdx_py import api, models


EXPECTED_METHODS = {
    "close", "set_timeout", "get_quote",
    "get_count", "get_code", "get_code_all", "get_stock_code_all",
    "get_etf_code_all", "get_index_code_all", "get_call_auction",
    "get_gbbq", "get_gbbq_all", "get_company_category",
    "get_company_content", "get_finance_info", "get_block_file_raw",
    "get_block_data", "get_report_file", "get_zhb_files", "get_tdx_zs",
    "get_tdx_bk", "get_block_data_with_index", "get_tdx_stat",
    "get_tdx_stat2", "get_xgsg", "get_sp_block", "get_tdx_hy",
    "get_minute", "get_history_minute", "get_trade", "get_minute_trade",
    "get_trade_all", "get_minute_trade_all", "get_history_trade",
    "get_history_minute_trade", "get_history_trade_day",
    "get_history_minute_trade_day", "get_history_trade_full",
    "get_history_trade_before", "get_kline", "get_kline_all",
    "get_kline_until", "get_kline_minute241_until", "get_index",
    "get_index_all", "get_index_until", "get_index_day_until",
    "ex_markets", "ex_count", "ex_instruments", "ex_quote",
    "ex_quote_list", "ex_bars", "ex_minute", "ex_hist_minute",
    "ex_trade", "ex_hist_trade", "ex_bars_range",
}

for period in (
    "minute", "5_minute", "15_minute", "30_minute", "60_minute",
    "hour", "day", "week", "month", "quarter", "year",
):
    EXPECTED_METHODS.update({
        f"get_kline_{period}",
        f"get_kline_{period}_all",
        f"get_kline_{period}_until",
    })

for period in ("minute", "5_minute", "15_minute", "30_minute", "60_minute", "day"):
    EXPECTED_METHODS.update({f"get_index_{period}", f"get_index_{period}_all"})

for period in ("week", "month", "quarter", "year"):
    EXPECTED_METHODS.add(f"get_index_{period}_all")


def main() -> None:
    missing = EXPECTED_METHODS.difference(dir(api.Client))
    assert not missing, f"missing public methods: {sorted(missing)}"
    assert callable(api.dial_ex_hq)

    assert api.EXCHANGE_SZ == 0
    assert api.EXCHANGE_SH == 1
    assert api.EXCHANGE_BJ == 2
    assert api.KLINE_DAY == 9
    assert api.CodePage is models.CodePage
    page = models.convert(
        {"count": 1, "list": [{"code": "600519", "name": "贵州茅台"}]},
        models.CodePage,
    )
    assert isinstance(page, models.CodePage)
    assert isinstance(page.list[0], models.Code)
    assert not isinstance(page, dict)
    assert page.list[0].code == "600519"

    kline = api.Kline()
    kline.time = "2026-07-22T15:00:00"
    kline.close = 10230
    assert kline.time == "2026-07-22T15:00:00"
    assert kline.close == 10230

    level = api.PriceLevel()
    level.buy = True
    level.price = 123456
    assert level.buy is True
    assert level.price == 123456

    # Public methods accept ordinary Python sequences.
    client = api.Client()
    try:
        client.get_quote(["sz000001", "sh600519"])
    except RuntimeError as error:
        assert "client is closed" in str(error)
    else:
        raise AssertionError("expected closed-client error")

    try:
        client.get_quote("sz000001")
    except RuntimeError as error:
        assert "client is closed" in str(error)
    else:
        raise AssertionError("expected closed-client error")

    try:
        api.dial("127.0.0.1:1", -1, False)
    except RuntimeError as error:
        assert "timeout_ms must be non-negative" in str(error)
    else:
        raise AssertionError("expected Go validation error")


if __name__ == "__main__":
    main()
