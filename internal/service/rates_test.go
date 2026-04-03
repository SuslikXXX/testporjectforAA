package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/vladislaveiknt/ratesd/internal/telemetry"
	"github.com/vladislaveiknt/ratesd/internal/testutil"
)

func TestRatesService_GetRates_DefaultCalc(t *testing.T) {
	fetcher := &testutil.FetcherStub{OB: testutil.NewTestOrderBook()}
	repo := &testutil.RepoStub{}
	calc := TopN{N: 0}

	svc := NewRatesService(fetcher, repo, calc, telemetry.NewMetrics(), zap.NewNop())
	rate, err := svc.GetRates(context.Background(), nil)

	require.NoError(t, err)
	assert.Equal(t, "80.89", rate.AskPrice)
	assert.Equal(t, "80.83", rate.BidPrice)
	assert.Equal(t, "topN(0)", rate.Method)
	assert.Equal(t, int64(1700000000), rate.Timestamp)
	assert.NotNil(t, repo.Saved)
}

func TestRatesService_GetRates_CustomCalc(t *testing.T) {
	fetcher := &testutil.FetcherStub{OB: testutil.NewTestOrderBook()}
	repo := &testutil.RepoStub{}
	customCalc := AvgNM{N: 0, M: 2}

	svc := NewRatesService(fetcher, repo, TopN{N: 0}, telemetry.NewMetrics(), zap.NewNop())
	rate, err := svc.GetRates(context.Background(), customCalc)

	require.NoError(t, err)
	assert.Equal(t, "80.90000000", rate.AskPrice)
	assert.Equal(t, "80.79333333", rate.BidPrice)
	assert.Equal(t, "avgNM(0,2)", rate.Method)
}

func TestRatesService_GetRates_FetcherError(t *testing.T) {
	fetcher := &testutil.FetcherStub{Err: errors.New("network error")}
	repo := &testutil.RepoStub{}

	svc := NewRatesService(fetcher, repo, TopN{N: 0}, telemetry.NewMetrics(), zap.NewNop())
	_, err := svc.GetRates(context.Background(), nil)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "fetch order book")
}

func TestRatesService_GetRates_RepoError(t *testing.T) {
	fetcher := &testutil.FetcherStub{OB: testutil.NewTestOrderBook()}
	repo := &testutil.RepoStub{Err: errors.New("db error")}

	svc := NewRatesService(fetcher, repo, TopN{N: 0}, telemetry.NewMetrics(), zap.NewNop())
	_, err := svc.GetRates(context.Background(), nil)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "save rate")
}

func TestRatesService_GetRates_CalcError(t *testing.T) {
	fetcher := &testutil.FetcherStub{OB: testutil.NewTestOrderBook()}
	repo := &testutil.RepoStub{}

	svc := NewRatesService(fetcher, repo, TopN{N: 100}, telemetry.NewMetrics(), zap.NewNop())
	_, err := svc.GetRates(context.Background(), nil)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "calculate ask price")
}
