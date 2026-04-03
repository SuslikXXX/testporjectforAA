package grinex

import "github.com/vladislaveiknt/ratesd/internal/domain"

// depthResponse represents the raw JSON response from Grinex spot depth API.
type depthResponse struct {
	Timestamp int64          `json:"timestamp"`
	Asks      []orderEntry   `json:"asks"`
	Bids      []orderEntry   `json:"bids"`
}

type orderEntry struct {
	Price  string `json:"price"`
	Volume string `json:"volume"`
	Amount string `json:"amount"`
}

func (r *depthResponse) toDomain() *domain.OrderBook {
	ob := &domain.OrderBook{
		Timestamp: r.Timestamp,
		Asks:      make([]domain.OrderEntry, len(r.Asks)),
		Bids:      make([]domain.OrderEntry, len(r.Bids)),
	}
	for i, a := range r.Asks {
		ob.Asks[i] = domain.OrderEntry{Price: a.Price, Volume: a.Volume, Amount: a.Amount}
	}
	for i, b := range r.Bids {
		ob.Bids[i] = domain.OrderEntry{Price: b.Price, Volume: b.Volume, Amount: b.Amount}
	}
	return ob
}
