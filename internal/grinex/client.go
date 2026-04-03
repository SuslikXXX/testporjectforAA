// Package grinex implements the HTTP client for the Grinex exchange API.
package grinex

import (
	"context"
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
	"go.opentelemetry.io/otel"
	"go.uber.org/zap"

	"github.com/vladislaveiknt/ratesd/internal/domain"
)

const (
	depthPath = "/api/v1/spot/depth"
	symbol    = "usdta7a5"
)

var tracer = otel.Tracer("grinex")

// Option configures the Grinex client.
type Option func(*Client)

// WithRetryCount overrides the default retry count.
func WithRetryCount(n int) Option {
	return func(c *Client) {
		c.http.SetRetryCount(n)
	}
}

// Client fetches order book data from the Grinex exchange.
type Client struct {
	http   *resty.Client
	logger *zap.Logger
}

// NewClient creates a new Grinex HTTP client.
func NewClient(baseURL string, timeout time.Duration, logger *zap.Logger, opts ...Option) *Client {
	c := &Client{
		http: resty.New().
			SetBaseURL(baseURL).
			SetTimeout(timeout).
			SetRetryCount(2).
			SetRetryWaitTime(1 * time.Second).
			AddRetryCondition(func(resp *resty.Response, err error) bool {
				if err != nil {
					return true
				}
				code := resp.StatusCode()
				return code >= 500 || code == 429
			}),
		logger: logger,
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

// FetchOrderBook retrieves the current USDT order book from Grinex.
func (c *Client) FetchOrderBook(ctx context.Context) (*domain.OrderBook, error) {
	ctx, span := tracer.Start(ctx, "grinex.FetchOrderBook")
	defer span.End()

	var result depthResponse

	resp, err := c.http.R().
		SetContext(ctx).
		SetQueryParam("symbol", symbol).
		SetResult(&result).
		Get(depthPath)

	if err != nil {
		c.logger.Error("grinex request failed", zap.Error(err))
		return nil, fmt.Errorf("grinex HTTP request: %w", err)
	}

	if resp.IsError() {
		c.logger.Error("grinex returned error status",
			zap.Int("status", resp.StatusCode()),
			zap.String("body", resp.String()),
		)
		return nil, fmt.Errorf("grinex returned status %d", resp.StatusCode())
	}

	if result.Timestamp == 0 && len(result.Asks) == 0 && len(result.Bids) == 0 {
		return nil, fmt.Errorf("grinex response could not be parsed (possible malformed JSON)")
	}

	if len(result.Asks) == 0 || len(result.Bids) == 0 {
		return nil, fmt.Errorf("grinex returned empty order book: asks=%d, bids=%d", len(result.Asks), len(result.Bids))
	}

	c.logger.Debug("grinex order book fetched",
		zap.Int("asks", len(result.Asks)),
		zap.Int("bids", len(result.Bids)),
		zap.Int64("timestamp", result.Timestamp),
	)

	return result.toDomain(), nil
}
