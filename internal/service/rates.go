package service

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.uber.org/zap"

	"github.com/vladislaveiknt/ratesd/internal/domain"
	"github.com/vladislaveiknt/ratesd/internal/telemetry"
)

var ratesTracer = otel.Tracer("service.rates")

// RatesService orchestrates fetching, calculating, and persisting exchange rates.
type RatesService struct {
	fetcher     domain.OrderBookFetcher
	repo        domain.RateRepository
	defaultCalc domain.PriceCalculator
	metrics     *telemetry.Metrics
	logger      *zap.Logger
}

// NewRatesService creates a new rates service.
func NewRatesService(
	fetcher domain.OrderBookFetcher,
	repo domain.RateRepository,
	defaultCalc domain.PriceCalculator,
	metrics *telemetry.Metrics,
	logger *zap.Logger,
) *RatesService {
	return &RatesService{
		fetcher:     fetcher,
		repo:        repo,
		defaultCalc: defaultCalc,
		metrics:     metrics,
		logger:      logger,
	}
}

// GetRates fetches the order book, calculates ask/bid prices, and saves the result.
// If calc is nil, the service default calculator is used.
func (s *RatesService) GetRates(ctx context.Context, calc domain.PriceCalculator) (*domain.Rate, error) {
	ctx, span := ratesTracer.Start(ctx, "RatesService.GetRates")
	defer span.End()

	start := time.Now()

	if calc == nil {
		calc = s.defaultCalc
	}

	ob, err := s.fetcher.FetchOrderBook(ctx)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "fetch order book failed")
		s.metrics.GrinexRequestErrors.Inc()
		return nil, fmt.Errorf("fetch order book: %w", err)
	}

	askPrice, err := calc.Calculate(ob.Asks)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "calculate ask price failed")
		return nil, fmt.Errorf("calculate ask price: %w", err)
	}

	bidPrice, err := calc.Calculate(ob.Bids)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "calculate bid price failed")
		return nil, fmt.Errorf("calculate bid price: %w", err)
	}

	rate := &domain.Rate{
		AskPrice:  askPrice,
		BidPrice:  bidPrice,
		Method:    calc.Name(),
		Timestamp: ob.Timestamp,
	}

	if err := s.repo.SaveRate(ctx, rate); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "save rate failed")
		return nil, fmt.Errorf("save rate: %w", err)
	}

	s.metrics.RatesFetchDuration.Observe(time.Since(start).Seconds())
	s.metrics.RatesFetchedTotal.Inc()

	s.logger.Info("rate fetched and saved",
		zap.String("ask", askPrice),
		zap.String("bid", bidPrice),
		zap.String("method", calc.Name()),
		zap.Int64("timestamp", ob.Timestamp),
	)

	return rate, nil
}
