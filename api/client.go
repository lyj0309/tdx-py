// Package api provides a small, stable API surface for generated Python bindings.
package api

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/injoyai/ios/client"
	"github.com/injoyai/tdx"
	"github.com/injoyai/tdx/protocol"
)

// Client owns one connection to a standard TDX quote server.
type Client struct {
	mu    sync.RWMutex
	inner *tdx.Client
}

// Dial connects to address. An empty address selects the default host list.
func Dial(address string, timeoutMS int, redial bool) (*Client, error) {
	if timeoutMS < 0 {
		return nil, errors.New("timeout_ms must be non-negative")
	}

	var opts []client.Option
	if redial {
		opts = append(opts, tdx.WithRedial())
	}

	var inner *tdx.Client
	var err error
	if address == "" {
		inner, err = tdx.DialHostsRange(tdx.Hosts, opts...)
	} else {
		inner, err = tdx.Dial(address, opts...)
	}
	if err != nil {
		return nil, err
	}
	if timeoutMS > 0 {
		inner.SetTimeout(time.Duration(timeoutMS) * time.Millisecond)
	}
	return &Client{inner: inner}, nil
}

// Close closes the underlying connection. It is safe to call more than once.
func (c *Client) Close() {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.inner != nil {
		c.inner.CloseAll()
		c.inner = nil
	}
}

func (c *Client) connection() (*tdx.Client, func(), error) {
	if c == nil {
		return nil, func() {}, errors.New("client is nil")
	}
	c.mu.RLock()
	if c.inner == nil {
		c.mu.RUnlock()
		return nil, func() {}, errors.New("client is closed")
	}
	return c.inner, c.mu.RUnlock, nil
}

// GetQuote returns level-1 quote data for all requested security codes.
func (c *Client) GetQuote(codes []string) ([]Quote, error) {
	if len(codes) == 0 {
		return nil, errors.New("codes must not be empty")
	}
	inner, unlock, err := c.connection()
	if err != nil {
		return nil, err
	}
	defer unlock()

	resp, err := inner.GetQuote(append([]string(nil), codes...)...)
	if err != nil {
		return nil, err
	}
	result := make([]Quote, 0, len(resp))
	for _, quote := range resp {
		result = append(result, newQuote(quote))
	}
	return result, nil
}

// GetKline returns one page of stock K-line data.
func (c *Client) GetKline(category int, code string, start int, count int) (*KlinePage, error) {
	if err := validatePage(category, code, start, count); err != nil {
		return nil, err
	}
	inner, unlock, err := c.connection()
	if err != nil {
		return nil, err
	}
	defer unlock()

	resp, err := inner.GetKline(uint8(category), code, uint16(start), uint16(count))
	if err != nil {
		return nil, err
	}
	return newKlinePage(resp), nil
}

// GetKlineAll returns all available stock K-line data for a category.
func (c *Client) GetKlineAll(category int, code string) (*KlinePage, error) {
	if err := validateCategoryAndCode(category, code); err != nil {
		return nil, err
	}
	inner, unlock, err := c.connection()
	if err != nil {
		return nil, err
	}
	defer unlock()

	resp, err := inner.GetKlineAll(uint8(category), code)
	if err != nil {
		return nil, err
	}
	return newKlinePage(resp), nil
}

// GetKlineUntil returns stock K-line data back to the specified inclusive time.
func (c *Client) GetKlineUntil(category int, code string, since string) (*KlinePage, error) {
	if err := validateCategoryAndCode(category, code); err != nil {
		return nil, err
	}
	cutoff, err := parseSince(since)
	if err != nil {
		return nil, err
	}
	inner, unlock, err := c.connection()
	if err != nil {
		return nil, err
	}
	defer unlock()

	resp, err := inner.GetKlineUntil(uint8(category), code, func(k *protocol.Kline) bool {
		return !cutoff.IsZero() && k.Time.Before(cutoff)
	})
	if err != nil {
		return nil, err
	}
	trimKlines(resp, cutoff)
	return newKlinePage(resp), nil
}

// GetKlineMinute241Until is the 241-minute variant including the 09:30 auction bar.
func (c *Client) GetKlineMinute241Until(code string, since string) (*KlinePage, error) {
	if code == "" {
		return nil, errors.New("code must not be empty")
	}
	cutoff, err := parseSince(since)
	if err != nil {
		return nil, err
	}
	inner, unlock, err := c.connection()
	if err != nil {
		return nil, err
	}
	defer unlock()

	resp, err := inner.GetKlineMinute241Until(code, func(k *protocol.Kline) bool {
		return !cutoff.IsZero() && k.Time.Before(cutoff)
	})
	if err != nil {
		return nil, err
	}
	trimKlines(resp, cutoff)
	return newKlinePage(resp), nil
}

// GetIndex returns one page of index K-line data.
func (c *Client) GetIndex(category int, code string, start int, count int) (*KlinePage, error) {
	if err := validatePage(category, code, start, count); err != nil {
		return nil, err
	}
	inner, unlock, err := c.connection()
	if err != nil {
		return nil, err
	}
	defer unlock()

	resp, err := inner.GetIndex(uint8(category), code, uint16(start), uint16(count))
	if err != nil {
		return nil, err
	}
	return newKlinePage(resp), nil
}

// GetIndexAll returns all available index K-line data for a category.
func (c *Client) GetIndexAll(category int, code string) (*KlinePage, error) {
	if err := validateCategoryAndCode(category, code); err != nil {
		return nil, err
	}
	inner, unlock, err := c.connection()
	if err != nil {
		return nil, err
	}
	defer unlock()

	resp, err := inner.GetIndexAll(uint8(category), code)
	if err != nil {
		return nil, err
	}
	return newKlinePage(resp), nil
}

// GetIndexUntil returns index K-line data back to the specified inclusive time.
func (c *Client) GetIndexUntil(category int, code string, since string) (*KlinePage, error) {
	if err := validateCategoryAndCode(category, code); err != nil {
		return nil, err
	}
	cutoff, err := parseSince(since)
	if err != nil {
		return nil, err
	}
	inner, unlock, err := c.connection()
	if err != nil {
		return nil, err
	}
	defer unlock()

	resp, err := inner.GetIndexUntil(uint8(category), code, func(k *protocol.Kline) bool {
		return !cutoff.IsZero() && k.Time.Before(cutoff)
	})
	if err != nil {
		return nil, err
	}
	trimKlines(resp, cutoff)
	return newKlinePage(resp), nil
}

func validatePage(category int, code string, start int, count int) error {
	if err := validateCategoryAndCode(category, code); err != nil {
		return err
	}
	if start < 0 || start > 65535 {
		return fmt.Errorf("start must be between 0 and 65535")
	}
	if count <= 0 || count > 800 {
		return fmt.Errorf("count must be between 1 and 800")
	}
	return nil
}

func validateCategoryAndCode(category int, code string) error {
	if category < 0 || category > int(protocol.TypeKlineYear) {
		return fmt.Errorf("category must be between 0 and %d", protocol.TypeKlineYear)
	}
	if code == "" {
		return errors.New("code must not be empty")
	}
	return nil
}

func parseSince(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	for _, layout := range []string{"2006-01-02T15:04:05", "2006-01-02", "20060102"} {
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, errors.New("since must use YYYY-MM-DD, YYYYMMDD, or YYYY-MM-DDTHH:MM:SS")
}

func trimKlines(response *protocol.KlineResp, cutoff time.Time) {
	if response == nil || cutoff.IsZero() {
		return
	}
	filtered := response.List[:0]
	for _, item := range response.List {
		if !item.Time.Before(cutoff) {
			filtered = append(filtered, item)
		}
	}
	response.List = filtered
	response.Count = uint16(len(filtered))
}
