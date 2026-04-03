// Package service contains the core business logic for rate calculation and orchestration.
package service

import (
	"fmt"

	"github.com/shopspring/decimal"
	"github.com/vladislaveiknt/ratesd/internal/domain"
)

// TopN returns the price at position N (0-based) from the entries slice.
type TopN struct {
	N uint32
}

func (t TopN) Calculate(entries []domain.OrderEntry) (string, error) {
	if len(entries) == 0 {
		return "", domain.ErrEmptyOrderBook
	}
	if int(t.N) >= len(entries) {
		return "", fmt.Errorf("%w: N=%d, len=%d", domain.ErrIndexOutOfBounds, t.N, len(entries))
	}
	return entries[t.N].Price, nil
}

func (t TopN) Name() string {
	return fmt.Sprintf("topN(%d)", t.N)
}

// AvgNM computes the average price over positions [N, M] (inclusive, 0-based).
type AvgNM struct {
	N uint32
	M uint32
}

func (a AvgNM) Calculate(entries []domain.OrderEntry) (string, error) {
	if len(entries) == 0 {
		return "", domain.ErrEmptyOrderBook
	}
	if a.N > a.M {
		return "", fmt.Errorf("%w: N=%d, M=%d", domain.ErrInvalidRange, a.N, a.M)
	}
	if int(a.M) >= len(entries) {
		return "", fmt.Errorf("%w: M=%d, len=%d", domain.ErrIndexOutOfBounds, a.M, len(entries))
	}

	sum := decimal.Zero
	count := int(a.M - a.N + 1)

	for i := a.N; i <= a.M; i++ {
		price, err := decimal.NewFromString(entries[i].Price)
		if err != nil {
			return "", fmt.Errorf("parse price at index %d: %w", i, err)
		}
		sum = sum.Add(price)
	}

	avg := sum.Div(decimal.NewFromInt(int64(count)))
	return avg.StringFixed(8), nil
}

func (a AvgNM) Name() string {
	return fmt.Sprintf("avgNM(%d,%d)", a.N, a.M)
}

// NewCalculator creates a PriceCalculator based on the method name and parameters.
func NewCalculator(method string, n, m uint32) (domain.PriceCalculator, error) {
	switch method {
	case "topN":
		return TopN{N: n}, nil
	case "avgNM":
		if n > m {
			return nil, fmt.Errorf("%w: N=%d, M=%d", domain.ErrInvalidRange, n, m)
		}
		return AvgNM{N: n, M: m}, nil
	default:
		return nil, fmt.Errorf("unknown price method: %s", method)
	}
}
