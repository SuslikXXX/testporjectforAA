package server

import (
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/vladislaveiknt/ratesd/internal/domain"
	ratesv1 "github.com/vladislaveiknt/ratesd/pkg/gen/rates/v1"
)

// NewGRPCServer creates a configured gRPC server with all handlers registered.
func NewGRPCServer(
	svc domain.RatesGetter,
	pinger DBPinger,
	newCalc domain.CalculatorFactory,
	version string,
	logger *zap.Logger,
) *grpc.Server {
	srv := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
		grpc.ChainUnaryInterceptor(
			loggingInterceptor(logger),
			recoveryInterceptor(logger),
		),
	)

	handler := NewHandler(svc, pinger, newCalc, version, logger)
	ratesv1.RegisterRatesServiceServer(srv, handler)
	reflection.Register(srv)

	return srv
}
