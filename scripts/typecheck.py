from typing import assert_type

from tdx_py import api, models


def check(client: api.Client) -> None:
    count = client.get_count(api.EXCHANGE_SH)
    assert_type(count, models.Count)
    assert_type(count.count, int)

    codes = client.get_code(api.EXCHANGE_SH, 0)
    assert_type(codes, models.CodePage)
    assert_type(codes.list[0], models.Code)
    assert_type(codes.list[0].name, str)

    finance = client.get_finance_info(api.EXCHANGE_SH, "600519")
    assert_type(finance, models.FinanceInfo)
    assert_type(finance.jing_li_run, float)

    markets = client.ex_markets()
    assert_type(markets, list[models.ExMarket])
    assert_type(client.ex_quote(31, "00700"), models.ExQuote)

    assert_type(client.get_block_file_raw(api.BLOCK_CONCEPT), bytes)
