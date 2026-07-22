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

func TestCheckedIntegerArguments(t *testing.T) {
	if _, err := checkedUint8("market", 256); err == nil {
		t.Fatal("expected uint8 range error")
	}
	if _, err := checkedUint16("start", -1); err == nil {
		t.Fatal("expected uint16 range error")
	}
	if _, err := checkedUint32("date", 1<<32); err == nil {
		t.Fatal("expected uint32 range error")
	}
	if _, _, err := checkedPage(0, 1801, 1800); err == nil {
		t.Fatal("expected page size error")
	}
}

func TestParseSince(t *testing.T) {
	for _, value := range []string{"2026-07-22", "20260722", "2026-07-22T15:00:00"} {
		if _, err := parseSince(value); err != nil {
			t.Fatalf("parseSince(%q): %v", value, err)
		}
	}
	if _, err := parseSince("22/07/2026"); err == nil {
		t.Fatal("expected date format error")
	}
}

func TestTrimKlines(t *testing.T) {
	response := &protocol.KlineResp{List: protocol.Klines{
		{Time: time.Date(2026, 7, 1, 15, 0, 0, 0, time.Local)},
		{Time: time.Date(2026, 7, 2, 15, 0, 0, 0, time.Local)},
	}}
	trimKlines(response, time.Date(2026, 7, 2, 0, 0, 0, 0, time.Local))
	if response.Count != 1 || len(response.List) != 1 || response.List[0].Time.Day() != 2 {
		t.Fatalf("unexpected filtered response: %#v", response)
	}
}
