package server

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/vladislaveiknt/ratesd/internal/domain"
	"github.com/vladislaveiknt/ratesd/internal/testutil"
	ratesv1 "github.com/vladislaveiknt/ratesd/pkg/gen/rates/v1"
)

// ratesGetterStub implements domain.RatesGetter for handler tests.
type ratesGetterStub struct {
	rate *domain.Rate
	err  error
}

func (s *ratesGetterStub) GetRates(_ context.Context, _ domain.PriceCalculator) (*domain.Rate, error) {
	return s.rate, s.err
}

func successGetter() *ratesGetterStub {
	return &ratesGetterStub{
		rate: &domain.Rate{
			ID:        1,
			AskPrice:  "80.89",
			BidPrice:  "80.83",
			Method:    "topN(0)",
			Timestamp: 1700000000,
		},
	}
}

// stubCalcFactory is a simple calculator factory for tests.
func stubCalcFactory(method string, n, m uint32) (domain.PriceCalculator, error) {
	switch method {
	case "topN":
		return stubCalc{name: fmt.Sprintf("topN(%d)", n)}, nil
	case "avgNM":
		return stubCalc{name: fmt.Sprintf("avgNM(%d,%d)", n, m)}, nil
	default:
		return nil, fmt.Errorf("unknown method: %s", method)
	}
}

type stubCalc struct{ name string }

func (s stubCalc) Calculate(_ []domain.OrderEntry) (string, error) { return "0", nil }
func (s stubCalc) Name() string                                    { return s.name }

func TestHandler_GetRates_Unspecified(t *testing.T) {
	handler := NewHandler(successGetter(), &testutil.PingerStub{}, stubCalcFactory, "v1", zap.NewNop())
	resp, err := handler.GetRates(context.Background(), &ratesv1.GetRatesRequest{
		Method: ratesv1.PriceMethod_PRICE_METHOD_UNSPECIFIED,
	})

	require.NoError(t, err)
	assert.Equal(t, "80.89", resp.AskPrice)
	assert.Equal(t, "80.83", resp.BidPrice)
	assert.Equal(t, "topN(0)", resp.Method)
}

func TestHandler_GetRates_TopN(t *testing.T) {
	handler := NewHandler(successGetter(), &testutil.PingerStub{}, stubCalcFactory, "v1", zap.NewNop())
	resp, err := handler.GetRates(context.Background(), &ratesv1.GetRatesRequest{
		Method: ratesv1.PriceMethod_PRICE_METHOD_TOP_N,
		N:      1,
	})

	require.NoError(t, err)
	assert.Equal(t, "80.89", resp.AskPrice)
}

func TestHandler_GetRates_AvgNM(t *testing.T) {
	handler := NewHandler(successGetter(), &testutil.PingerStub{}, stubCalcFactory, "v1", zap.NewNop())
	resp, err := handler.GetRates(context.Background(), &ratesv1.GetRatesRequest{
		Method: ratesv1.PriceMethod_PRICE_METHOD_AVG_NM,
		N:      0,
		M:      2,
	})

	require.NoError(t, err)
	assert.Equal(t, "80.89", resp.AskPrice)
}

func TestHandler_GetRates_ServiceError(t *testing.T) {
	getter := &ratesGetterStub{err: errors.New("network")}
	handler := NewHandler(getter, &testutil.PingerStub{}, stubCalcFactory, "v1", zap.NewNop())
	_, err := handler.GetRates(context.Background(), &ratesv1.GetRatesRequest{})

	require.Error(t, err)
}

func TestHandler_GetRates_DomainError(t *testing.T) {
	getter := &ratesGetterStub{err: fmt.Errorf("calculate ask price: %w", domain.ErrIndexOutOfBounds)}
	handler := NewHandler(getter, &testutil.PingerStub{}, stubCalcFactory, "v1", zap.NewNop())
	_, err := handler.GetRates(context.Background(), &ratesv1.GetRatesRequest{})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "InvalidArgument")
}

func TestHandler_Health_Serving(t *testing.T) {
	handler := NewHandler(successGetter(), &testutil.PingerStub{}, stubCalcFactory, "v1.0.0", zap.NewNop())
	resp, err := handler.Health(context.Background(), &ratesv1.HealthRequest{})

	require.NoError(t, err)
	assert.Equal(t, ratesv1.HealthResponse_SERVING, resp.Status)
	assert.Equal(t, "v1.0.0", resp.Version)
}

func TestHandler_Health_NotServing(t *testing.T) {
	handler := NewHandler(
		successGetter(),
		&testutil.PingerStub{Err: errors.New("db down")},
		stubCalcFactory,
		"v1.0.0",
		zap.NewNop(),
	)
	resp, err := handler.Health(context.Background(), &ratesv1.HealthRequest{})

	require.NoError(t, err)
	assert.Equal(t, ratesv1.HealthResponse_NOT_SERVING, resp.Status)
}
