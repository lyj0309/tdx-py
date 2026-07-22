package api

import "github.com/injoyai/tdx/protocol"

// Price is stored in one-thousandth of a CNY, matching the Go protocol package.
type Price int64

// Yuan returns the price expressed in CNY.
func (p Price) Yuan() float64 {
	return float64(p) / 1000
}

// PriceLevel represents one buy or sell level.
type PriceLevel struct {
	Buy    bool
	Price  Price
	Number int
}

// Kline is the Python-facing K-line data transfer object.
type Kline struct {
	Time      string
	Last      Price
	Open      Price
	High      Price
	Low       Price
	Close     Price
	Order     int
	Volume    int64
	Amount    Price
	UpCount   int
	DownCount int
}

// KlinePage contains the number of returned records and their values.
type KlinePage struct {
	Count int
	List  []Kline
}

// Quote is the stable Python-facing quote representation.
type Quote struct {
	Exchange   string
	Code       string
	Active     int
	ServerTime string
	Kline      Kline
	BuyLevels  []PriceLevel
	SellLevels []PriceLevel
	Current    int
	Inside     int
	Outside    int
	Rate       float64
}

func newPriceLevel(value protocol.PriceLevel) PriceLevel {
	return PriceLevel{Buy: value.Buy, Price: Price(value.Price), Number: value.Number}
}

func newKline(value *protocol.Kline) Kline {
	if value == nil {
		return Kline{}
	}
	return Kline{
		Time: value.Time.Format("2006-01-02T15:04:05"), Last: Price(value.Last),
		Open: Price(value.Open), High: Price(value.High), Low: Price(value.Low),
		Close: Price(value.Close), Order: value.Order, Volume: value.Volume,
		Amount: Price(value.Amount), UpCount: value.UpCount, DownCount: value.DownCount,
	}
}

func newKlinePage(value *protocol.KlineResp) *KlinePage {
	if value == nil {
		return &KlinePage{}
	}
	result := &KlinePage{Count: int(value.Count), List: make([]Kline, 0, len(value.List))}
	for _, item := range value.List {
		result.List = append(result.List, newKline(item))
	}
	return result
}

func newQuote(value *protocol.Quote) Quote {
	if value == nil {
		return Quote{}
	}
	result := Quote{
		Exchange: value.Exchange.String(), Code: value.Code, Active: int(value.Active1),
		ServerTime: value.ServerTime, Kline: newKline(value.Kline),
		BuyLevels:  make([]PriceLevel, 0, len(value.BuyLevel)),
		SellLevels: make([]PriceLevel, 0, len(value.SellLevel)),
		Current:    value.Intuition, Inside: value.InsideDish, Outside: value.OuterDisc, Rate: value.Rate,
	}
	for _, level := range value.BuyLevel {
		result.BuyLevels = append(result.BuyLevels, newPriceLevel(level))
	}
	for _, level := range value.SellLevel {
		result.SellLevels = append(result.SellLevels, newPriceLevel(level))
	}
	return result
}
