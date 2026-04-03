// Package server implements the gRPC transport layer.
package server

import (
	"context"
	"errors"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/vladislaveiknt/ratesd/internal/domain"
	ratesv1 "github.com/vladislaveiknt/ratesd/pkg/gen/rates/v1"
)

// Handler implements the RatesService gRPC server.
type Handler struct {
	ratesv1.UnimplementedRatesServiceServer
	svc        domain.RatesGetter
	pinger     DBPinger
	newCalc    domain.CalculatorFactory
	version    string
	logger     *zap.Logger
}

// DBPinger abstracts database health checking.
type DBPinger interface {
	PingContext(ctx context.Context) error
}

// NewHandler creates a new gRPC handler.
func NewHandler(svc domain.RatesGetter, pinger DBPinger, newCalc domain.CalculatorFactory, version string, logger *zap.Logger) *Handler {
	return &Handler{svc: svc, pinger: pinger, newCalc: newCalc, version: version, logger: logger}
}

// GetRates handles the GetRates RPC.
func (h *Handler) GetRates(ctx context.Context, req *ratesv1.GetRatesRequest) (*ratesv1.GetRatesResponse, error) {
	var calc domain.PriceCalculator

	switch req.GetMethod() {
	case ratesv1.PriceMethod_PRICE_METHOD_TOP_N:
		c, err := h.newCalc("topN", req.GetN(), 0)
		if err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "invalid calculator params: %v", err)
		}
		calc = c
	case ratesv1.PriceMethod_PRICE_METHOD_AVG_NM:
		c, err := h.newCalc("avgNM", req.GetN(), req.GetM())
		if err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "invalid calculator params: %v", err)
		}
		calc = c
	case ratesv1.PriceMethod_PRICE_METHOD_UNSPECIFIED:
		calc = nil
	default:
		return nil, status.Errorf(codes.InvalidArgument, "unknown price method: %v", req.GetMethod())
	}

	rate, err := h.svc.GetRates(ctx, calc)
	if err != nil {
		return nil, mapDomainError(err, h.logger)
	}

	return &ratesv1.GetRatesResponse{
		AskPrice:  rate.AskPrice,
		BidPrice:  rate.BidPrice,
		Timestamp: rate.Timestamp,
		Method:    rate.Method,
	}, nil
}

// Health reports the service health status by pinging the database.
func (h *Handler) Health(ctx context.Context, _ *ratesv1.HealthRequest) (*ratesv1.HealthResponse, error) {
	st := ratesv1.HealthResponse_SERVING
	if err := h.pinger.PingContext(ctx); err != nil {
		st = ratesv1.HealthResponse_NOT_SERVING
	}

	return &ratesv1.HealthResponse{
		Status:  st,
		Version: h.version,
	}, nil
}

// mapDomainError converts domain errors to gRPC status errors.
// Internal errors are logged but not exposed to the client (#8).
func mapDomainError(err error, logger *zap.Logger) error {
	switch {
	case errors.Is(err, domain.ErrIndexOutOfBounds),
		errors.Is(err, domain.ErrEmptyOrderBook),
		errors.Is(err, domain.ErrInvalidRange):
		return status.Errorf(codes.InvalidArgument, "%v", err)
	default:
		logger.Error("internal error in GetRates", zap.Error(err))
		return status.Errorf(codes.Internal, "internal error")
	}
}
