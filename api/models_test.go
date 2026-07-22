package api

import (
	"testing"
	"time"

	"github.com/injoyai/tdx/protocol"
)

func TestPriceYuan(t *testing.T) {
	if got := Price(123456).Yuan(); got != 123.456 {
		t.Fatalf("Price.Yuan() = %v, want 123.456", got)
	}
}

func TestNewKline(t *testing.T) {
	value := &protocol.Kline{
		Time: time.Date(2026, 7, 22, 15, 0, 0, 0, time.Local),
		Open: protocol.Price(10120), Close: protocol.Price(10230), Volume: 99,
	}
	got := newKline(value)
	if got.Time != "2026-07-22T15:00:00" || got.Open != 10120 || got.Close != 10230 || got.Volume != 99 {
		t.Fatalf("unexpected conversion: %#v", got)
	}
}

func TestValidatePage(t *testing.T) {
	if err := validatePage(int(protocol.TypeKlineDay), "sh600519", 0, 800); err != nil {
		t.Fatal(err)
	}
	if err := validatePage(int(protocol.TypeKlineDay), "sh600519", 0, 801); err == nil {
		t.Fatal("expected count validation error")
	}
}
