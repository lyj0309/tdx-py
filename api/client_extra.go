package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/injoyai/tdx"
	"github.com/injoyai/tdx/protocol"
)

func (c *Client) queryJSON(query func(*tdx.Client) (any, error)) (string, error) {
	inner, unlock, err := c.connection()
	if err != nil {
		return "", err
	}
	defer unlock()

	value, err := query(inner)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return "", fmt.Errorf("encode response: %w", err)
	}
	return string(data), nil
}

func checkedUint8(name string, value int) (uint8, error) {
	if value < 0 || value > 255 {
		return 0, fmt.Errorf("%s must be between 0 and 255", name)
	}
	return uint8(value), nil
}

func checkedUint16(name string, value int) (uint16, error) {
	if value < 0 || value > 65535 {
		return 0, fmt.Errorf("%s must be between 0 and 65535", name)
	}
	return uint16(value), nil
}

func checkedUint32(name string, value int64) (uint32, error) {
	if value < 0 || value > 1<<32-1 {
		return 0, fmt.Errorf("%s must be between 0 and 4294967295", name)
	}
	return uint32(value), nil
}

// SetTimeout changes the request timeout in milliseconds.
func (c *Client) SetTimeout(timeoutMS int) error {
	if timeoutMS < 0 {
		return errors.New("timeout_ms must be non-negative")
	}
	inner, unlock, err := c.connection()
	if err != nil {
		return err
	}
	defer unlock()
	inner.SetTimeout(time.Duration(timeoutMS) * time.Millisecond)
	return nil
}

// GetCount returns the number of securities in an exchange as JSON.
func (c *Client) GetCount(exchange int) (string, error) {
	ex, err := checkedUint8("exchange", exchange)
	if err != nil {
		return "", err
	}
	return c.queryJSON(func(inner *tdx.Client) (any, error) {
		return inner.GetCount(protocol.Exchange(ex))
	})
}

// GetCode returns one page of security metadata as JSON.
func (c *Client) GetCode(exchange int, start int) (string, error) {
	ex, err := checkedUint8("exchange", exchange)
	if err != nil {
		return "", err
	}
	position, err := checkedUint16("start", start)
	if err != nil {
		return "", err
	}
	return c.queryJSON(func(inner *tdx.Client) (any, error) {
		return inner.GetCode(protocol.Exchange(ex), position)
	})
}

// GetCodeAll returns all security metadata for an exchange as JSON.
func (c *Client) GetCodeAll(exchange int) (string, error) {
	ex, err := checkedUint8("exchange", exchange)
	if err != nil {
		return "", err
	}
	return c.queryJSON(func(inner *tdx.Client) (any, error) {
		return inner.GetCodeAll(protocol.Exchange(ex))
	})
}

func (c *Client) GetStockCodeAll() (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetStockCodeAll() })
}

func (c *Client) GetETFCodeAll() (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetETFCodeAll() })
}

func (c *Client) GetIndexCodeAll() (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetIndexCodeAll() })
}

func (c *Client) GetCallAuction(code string) (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetCallAuction(code) })
}

func (c *Client) GetGbbq(code string) (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetGbbq(code) })
}

func (c *Client) GetGbbqAll() (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetGbbqAll() })
}

func (c *Client) GetCompanyCategory(exchange int, code string) (string, error) {
	ex, err := checkedUint8("exchange", exchange)
	if err != nil {
		return "", err
	}
	return c.queryJSON(func(inner *tdx.Client) (any, error) {
		return inner.GetCompanyCategory(protocol.Exchange(ex), code)
	})
}

func (c *Client) GetCompanyContent(exchange int, code string, filename string, start int64, length int64) (string, error) {
	ex, err := checkedUint8("exchange", exchange)
	if err != nil {
		return "", err
	}
	position, err := checkedUint32("start", start)
	if err != nil {
		return "", err
	}
	size, err := checkedUint32("length", length)
	if err != nil {
		return "", err
	}
	return c.queryJSON(func(inner *tdx.Client) (any, error) {
		return inner.GetCompanyContent(protocol.Exchange(ex), code, filename, position, size)
	})
}

func (c *Client) GetFinanceInfo(exchange int, code string) (string, error) {
	ex, err := checkedUint8("exchange", exchange)
	if err != nil {
		return "", err
	}
	return c.queryJSON(func(inner *tdx.Client) (any, error) {
		return inner.GetFinanceInfo(protocol.Exchange(ex), code)
	})
}

func (c *Client) GetBlockFileRaw(file string) (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetBlockFileRaw(file) })
}

func (c *Client) GetBlockData(file string) (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetBlockData(file) })
}

func (c *Client) GetReportFile(file string) (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetReportFile(file) })
}

func (c *Client) GetZHBFiles() (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetZHBFiles() })
}

func (c *Client) GetTdxZs() (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetTdxZs() })
}

func (c *Client) GetTdxBk() (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetTdxBk() })
}

func (c *Client) GetBlockDataWithIndex(file string) (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetBlockDataWithIndex(file) })
}

func (c *Client) GetTdxStat() (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetTdxStat() })
}

func (c *Client) GetTdxStat2() (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetTdxStat2() })
}

func (c *Client) GetXgsg() (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetXgsg() })
}

func (c *Client) GetSpBlock() (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetSpBlock() })
}

func (c *Client) GetTdxHy() (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetTdxHy() })
}

func (c *Client) GetMinute(code string) (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetMinute(code) })
}

func (c *Client) GetHistoryMinute(date string, code string) (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetHistoryMinute(date, code) })
}

func checkedPage(start int, count int, limit int) (uint16, uint16, error) {
	position, err := checkedUint16("start", start)
	if err != nil {
		return 0, 0, err
	}
	if count <= 0 || count > limit {
		return 0, 0, fmt.Errorf("count must be between 1 and %d", limit)
	}
	return position, uint16(count), nil
}

func (c *Client) GetTrade(code string, start int, count int) (string, error) {
	return c.GetMinuteTrade(code, start, count)
}

func (c *Client) GetMinuteTrade(code string, start int, count int) (string, error) {
	position, size, err := checkedPage(start, count, 1800)
	if err != nil {
		return "", err
	}
	return c.queryJSON(func(inner *tdx.Client) (any, error) {
		return inner.GetMinuteTrade(code, position, size)
	})
}

func (c *Client) GetTradeAll(code string) (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetTradeAll(code) })
}

func (c *Client) GetMinuteTradeAll(code string) (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetMinuteTradeAll(code) })
}

func (c *Client) GetHistoryTrade(date string, code string, start int, count int) (string, error) {
	return c.GetHistoryMinuteTrade(date, code, start, count)
}

func (c *Client) GetHistoryMinuteTrade(date string, code string, start int, count int) (string, error) {
	position, size, err := checkedPage(start, count, 2000)
	if err != nil {
		return "", err
	}
	return c.queryJSON(func(inner *tdx.Client) (any, error) {
		return inner.GetHistoryMinuteTrade(date, code, position, size)
	})
}

func (c *Client) GetHistoryTradeDay(date string, code string) (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetHistoryTradeDay(date, code) })
}

func (c *Client) GetHistoryMinuteTradeDay(date string, code string) (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.GetHistoryMinuteTradeDay(date, code) })
}

func (c *Client) GetHistoryTradeFull(code string) (string, error) {
	return c.getHistoryTradeBefore(code, time.Now())
}

func (c *Client) GetHistoryTradeBefore(code string, before string) (string, error) {
	cutoff, err := parseSince(before)
	if err != nil {
		return "", err
	}
	if cutoff.IsZero() {
		return "", errors.New("before must not be empty")
	}
	return c.getHistoryTradeBefore(code, cutoff)
}

func (c *Client) getHistoryTradeBefore(code string, before time.Time) (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) {
		monthly, err := inner.GetKlineMonthAll(code)
		if err != nil || len(monthly.List) == 0 {
			return nil, err
		}
		calendar, err := inner.GetIndexDayAll("sh000001")
		if err != nil {
			return nil, err
		}
		first := monthly.List[0].Time
		trades := protocol.Trades(nil)
		for _, day := range calendar.List {
			if day.Time.Before(first) || !day.Time.Before(before) {
				continue
			}
			response, err := inner.GetHistoryTradeDay(day.Time.Format("20060102"), code)
			if err != nil {
				return nil, err
			}
			trades = append(trades, response.List...)
		}
		return trades, nil
	})
}

// Extended quote methods require a client created by DialExHq.
func (c *Client) ExMarkets() (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.ExMarkets() })
}

func (c *Client) ExCount() (string, error) {
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.ExCount() })
}

func (c *Client) ExInstruments(start int64, count int) (string, error) {
	position, err := checkedUint32("start", start)
	if err != nil {
		return "", err
	}
	size, err := checkedUint16("count", count)
	if err != nil || size == 0 {
		if err != nil {
			return "", err
		}
		return "", errors.New("count must be greater than zero")
	}
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.ExInstruments(position, size) })
}

func (c *Client) ExQuote(market int, code string) (string, error) {
	m, err := checkedUint8("market", market)
	if err != nil {
		return "", err
	}
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.ExQuote(m, code) })
}

func (c *Client) ExQuoteList(market int, category int, start int, count int) (string, error) {
	m, err := checkedUint8("market", market)
	if err != nil {
		return "", err
	}
	cat, err := checkedUint8("category", category)
	if err != nil {
		return "", err
	}
	position, size, err := checkedPage(start, count, 65535)
	if err != nil {
		return "", err
	}
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.ExQuoteList(m, cat, position, size) })
}

func (c *Client) ExBars(category int, market int, code string, start int, count int) (string, error) {
	cat, err := checkedUint8("category", category)
	if err != nil {
		return "", err
	}
	m, err := checkedUint8("market", market)
	if err != nil {
		return "", err
	}
	position, size, err := checkedPage(start, count, 65535)
	if err != nil {
		return "", err
	}
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.ExBars(cat, m, code, position, size) })
}

func (c *Client) ExMinute(market int, code string) (string, error) {
	m, err := checkedUint8("market", market)
	if err != nil {
		return "", err
	}
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.ExMinute(m, code) })
}

func (c *Client) ExHistMinute(market int, code string, date int64) (string, error) {
	m, err := checkedUint8("market", market)
	if err != nil {
		return "", err
	}
	d, err := checkedUint32("date", date)
	if err != nil {
		return "", err
	}
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.ExHistMinute(m, code, d) })
}

func (c *Client) ExTrade(market int, code string, start int, count int) (string, error) {
	m, err := checkedUint8("market", market)
	if err != nil {
		return "", err
	}
	position, size, err := checkedPage(start, count, 65535)
	if err != nil {
		return "", err
	}
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.ExTrade(m, code, position, size) })
}

func (c *Client) ExHistTrade(market int, code string, date int64, start int, count int) (string, error) {
	m, err := checkedUint8("market", market)
	if err != nil {
		return "", err
	}
	d, err := checkedUint32("date", date)
	if err != nil {
		return "", err
	}
	position, size, err := checkedPage(start, count, 65535)
	if err != nil {
		return "", err
	}
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.ExHistTrade(m, code, d, position, size) })
}

func (c *Client) ExBarsRange(market int, code string, date int64, date2 int64) (string, error) {
	m, err := checkedUint8("market", market)
	if err != nil {
		return "", err
	}
	from, err := checkedUint32("date", date)
	if err != nil {
		return "", err
	}
	to, err := checkedUint32("date2", date2)
	if err != nil {
		return "", err
	}
	return c.queryJSON(func(inner *tdx.Client) (any, error) { return inner.ExBarsRange(m, code, from, to) })
}

// DialExHq connects to an extended quote server. An empty address selects a default host.
func DialExHq(address string, timeoutMS int, redial bool) (*Client, error) {
	if timeoutMS < 0 {
		return nil, errors.New("timeout_ms must be non-negative")
	}
	var inner *tdx.Client
	var err error
	if address == "" {
		inner, err = tdx.DialExHqDefault(tdx.WithRedial(redial))
	} else {
		inner, err = tdx.DialExHq(address, tdx.WithRedial(redial))
	}
	if err != nil {
		return nil, err
	}
	if timeoutMS > 0 {
		inner.SetTimeout(time.Duration(timeoutMS) * time.Millisecond)
	}
	return &Client{inner: inner}, nil
}
