// Package testutil provides shared test doubles for domain interfaces.
package testutil

import (
	"context"

	"github.com/vladislaveiknt/ratesd/internal/domain"
)

// FetcherStub implements domain.OrderBookFetcher for testing.
type FetcherStub struct {
	OB  *domain.OrderBook
	Err error
}

func (f *FetcherStub) FetchOrderBook(_ context.Context) (*domain.OrderBook, error) {
	return f.OB, f.Err
}

// RepoStub implements domain.RateRepository for testing.
type RepoStub struct {
	Saved *domain.Rate
	Err   error
}

func (r *RepoStub) SaveRate(_ context.Context, rate *domain.Rate) error {
	r.Saved = rate
	rate.ID = 1
	return r.Err
}

// PingerStub implements server.DBPinger for testing.
type PingerStub struct {
	Err error
}

func (p *PingerStub) PingContext(_ context.Context) error {
	return p.Err
}

// NewTestOrderBook creates a standard order book for testing.
func NewTestOrderBook() *domain.OrderBook {
	return &domain.OrderBook{
		Timestamp: 1700000000,
		Asks: []domain.OrderEntry{
			{Price: "80.89"},
			{Price: "80.90"},
			{Price: "80.91"},
		},
		Bids: []domain.OrderEntry{
			{Price: "80.83"},
			{Price: "80.80"},
			{Price: "80.75"},
		},
	}
}
