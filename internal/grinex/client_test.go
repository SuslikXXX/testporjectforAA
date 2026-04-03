package grinex

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

const testResponse = `{
  "timestamp": 1700000000,
  "asks": [
    {"price": "80.89", "volume": "100.0", "amount": "8089.0"},
    {"price": "80.90", "volume": "200.0", "amount": "16180.0"}
  ],
  "bids": [
    {"price": "80.83", "volume": "503.0", "amount": "40657.49"},
    {"price": "80.80", "volume": "100.0", "amount": "8080.0"}
  ]
}`

func TestClient_FetchOrderBook(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v1/spot/depth", r.URL.Path)
		assert.Equal(t, "usdta7a5", r.URL.Query().Get("symbol"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(testResponse))
	}))
	defer srv.Close()

	client := NewClient(srv.URL, 5*time.Second, zap.NewNop())
	ob, err := client.FetchOrderBook(context.Background())

	require.NoError(t, err)
	require.NotNil(t, ob)
	assert.Equal(t, int64(1700000000), ob.Timestamp)
	assert.Len(t, ob.Asks, 2)
	assert.Len(t, ob.Bids, 2)
	assert.Equal(t, "80.89", ob.Asks[0].Price)
	assert.Equal(t, "80.83", ob.Bids[0].Price)
}

func TestClient_FetchOrderBook_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	client := NewClient(srv.URL, 5*time.Second, zap.NewNop(), WithRetryCount(0))
	_, err := client.FetchOrderBook(context.Background())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "500")
}

func TestClient_FetchOrderBook_InvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{invalid`))
	}))
	defer srv.Close()

	client := NewClient(srv.URL, 5*time.Second, zap.NewNop(), WithRetryCount(0))
	_, err := client.FetchOrderBook(context.Background())

	require.Error(t, err)
}

func TestClient_FetchOrderBook_EmptyOrderBook(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"timestamp": 1700000000, "asks": [], "bids": []}`))
	}))
	defer srv.Close()

	client := NewClient(srv.URL, 5*time.Second, zap.NewNop())
	_, err := client.FetchOrderBook(context.Background())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "empty order book")
}

func TestClient_FetchOrderBook_Timeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(3 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := NewClient(srv.URL, 500*time.Millisecond, zap.NewNop(), WithRetryCount(0))
	_, err := client.FetchOrderBook(context.Background())

	require.Error(t, err)
}
