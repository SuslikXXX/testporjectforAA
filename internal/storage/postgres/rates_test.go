package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/vladislaveiknt/ratesd/internal/domain"
)

func TestRateRepo_SaveRate(t *testing.T) {
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer mockDB.Close()

	db := sqlx.NewDb(mockDB, "sqlmock")
	repo := NewRateRepo(db)

	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "created_at"}).
		AddRow(int64(42), now)

	mock.ExpectQuery(`INSERT INTO rates`).
		WithArgs("80.89", "80.83", "topN(0)", int64(1700000000)).
		WillReturnRows(rows)

	rate := &domain.Rate{
		AskPrice:  "80.89",
		BidPrice:  "80.83",
		Method:    "topN(0)",
		Timestamp: 1700000000,
	}

	err = repo.SaveRate(context.Background(), rate)

	require.NoError(t, err)
	assert.Equal(t, int64(42), rate.ID)
	assert.Equal(t, now, rate.CreatedAt)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestRateRepo_SaveRate_DBError(t *testing.T) {
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer mockDB.Close()

	db := sqlx.NewDb(mockDB, "sqlmock")
	repo := NewRateRepo(db)

	mock.ExpectQuery(`INSERT INTO rates`).
		WithArgs("80.89", "80.83", "topN(0)", int64(1700000000)).
		WillReturnError(assert.AnError)

	rate := &domain.Rate{
		AskPrice:  "80.89",
		BidPrice:  "80.83",
		Method:    "topN(0)",
		Timestamp: 1700000000,
	}

	err = repo.SaveRate(context.Background(), rate)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "insert rate")
	require.NoError(t, mock.ExpectationsWereMet())
}
