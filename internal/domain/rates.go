// Package domain defines core business types and interfaces with zero external dependencies.
package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrIndexOutOfBounds = errors.New("index out of bounds")
	ErrEmptyOrderBook   = errors.New("empty order book entries")
	ErrInvalidRange     = errors.New("invalid range: n must be <= m")
)

// OrderEntry represents a single price level in the order book.
type OrderEntry struct {
	Price  string
	Volume string
	Amount string
}

// OrderBook represents the exchange order book snapshot.
type OrderBook struct {
	Timestamp int64
	Asks      []OrderEntry
	Bids      []OrderEntry
}

// Rate represents a calculated and persisted exchange rate.
type Rate struct {
	ID        int64
	AskPrice  string
	BidPrice  string
	Method    string
	Timestamp int64
	CreatedAt time.Time
}

// OrderBookFetcher retrieves the current order book from an exchange.
type OrderBookFetcher interface {
	FetchOrderBook(ctx context.Context) (*OrderBook, error)
}

// RateRepository persists exchange rates.
type RateRepository interface {
	SaveRate(ctx context.Context, rate *Rate) error
}

// PriceCalculator computes a single price value from a slice of order entries.
type PriceCalculator interface {
	Calculate(entries []OrderEntry) (string, error)
	Name() string
}

// RatesGetter fetches, calculates, and persists exchange rates.
type RatesGetter interface {
	GetRates(ctx context.Context, calc PriceCalculator) (*Rate, error)
}

// CalculatorFactory creates PriceCalculator instances from method name and parameters.
type CalculatorFactory func(method string, n, m uint32) (PriceCalculator, error)
