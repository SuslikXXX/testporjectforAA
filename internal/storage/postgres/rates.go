// Package postgres implements the domain.RateRepository using PostgreSQL.
package postgres

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"

	"github.com/vladislaveiknt/ratesd/internal/domain"
)

var tracer = otel.Tracer("postgres")

// RateRepo persists rates to PostgreSQL.
type RateRepo struct {
	db *sqlx.DB
}

// NewRateRepo creates a new PostgreSQL rate repository.
func NewRateRepo(db *sqlx.DB) *RateRepo {
	return &RateRepo{db: db}
}

const insertRateQuery = `
	INSERT INTO rates (ask_price, bid_price, method, timestamp)
	VALUES ($1, $2, $3, $4)
	RETURNING id, created_at`

// SaveRate inserts a new rate record into the database.
func (r *RateRepo) SaveRate(ctx context.Context, rate *domain.Rate) error {
	ctx, span := tracer.Start(ctx, "postgres.SaveRate")
	defer span.End()

	err := r.db.QueryRowContext(ctx, insertRateQuery,
		rate.AskPrice,
		rate.BidPrice,
		rate.Method,
		rate.Timestamp,
	).Scan(&rate.ID, &rate.CreatedAt)

	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "insert rate failed")
		return fmt.Errorf("insert rate: %w", err)
	}

	return nil
}
