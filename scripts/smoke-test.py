from tdx_py import api


def main() -> None:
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
