package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vladislaveiknt/ratesd/internal/domain"
)

var testEntries = []domain.OrderEntry{
	{Price: "80.89"},
	{Price: "80.90"},
	{Price: "80.91"},
	{Price: "80.94"},
	{Price: "81.00"},
}

func TestTopN_Calculate(t *testing.T) {
	tests := []struct {
		name    string
		entries []domain.OrderEntry
		n       uint32
		want    string
		wantErr bool
	}{
		{
			name:    "first element",
			entries: testEntries,
			n:       0,
			want:    "80.89",
		},
		{
			name:    "middle element",
			entries: testEntries,
			n:       2,
			want:    "80.91",
		},
		{
			name:    "last element",
			entries: testEntries,
			n:       4,
			want:    "81.00",
		},
		{
			name:    "out of bounds",
			entries: testEntries,
			n:       10,
			wantErr: true,
		},
		{
			name:    "empty slice",
			entries: nil,
			n:       0,
			wantErr: true,
		},
		{
			name:    "single element",
			entries: []domain.OrderEntry{{Price: "42.00"}},
			n:       0,
			want:    "42.00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calc := TopN{N: tt.n}
			got, err := calc.Calculate(tt.entries)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestTopN_Name(t *testing.T) {
	calc := TopN{N: 3}
	assert.Equal(t, "topN(3)", calc.Name())
}

func TestAvgNM_Calculate(t *testing.T) {
	tests := []struct {
		name    string
		entries []domain.OrderEntry
		n       uint32
		m       uint32
		want    string
		wantErr bool
	}{
		{
			name:    "average of first three",
			entries: testEntries,
			n:       0,
			m:       2,
			want:    "80.90000000",
		},
		{
			name:    "single element range",
			entries: testEntries,
			n:       1,
			m:       1,
			want:    "80.90000000",
		},
		{
			name:    "full range",
			entries: testEntries,
			n:       0,
			m:       4,
			want:    "80.92800000",
		},
		{
			name:    "n greater than m",
			entries: testEntries,
			n:       3,
			m:       1,
			wantErr: true,
		},
		{
			name:    "m out of bounds",
			entries: testEntries,
			n:       0,
			m:       10,
			wantErr: true,
		},
		{
			name:    "empty entries",
			entries: nil,
			n:       0,
			m:       0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calc := AvgNM{N: tt.n, M: tt.m}
			got, err := calc.Calculate(tt.entries)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestAvgNM_Name(t *testing.T) {
	calc := AvgNM{N: 1, M: 5}
	assert.Equal(t, "avgNM(1,5)", calc.Name())
}

func TestNewCalculator(t *testing.T) {
	tests := []struct {
		name    string
		method  string
		n, m    uint32
		wantErr bool
	}{
		{name: "topN", method: "topN", n: 0, wantErr: false},
		{name: "avgNM", method: "avgNM", n: 0, m: 5, wantErr: false},
		{name: "avgNM_invalid_range", method: "avgNM", n: 5, m: 2, wantErr: true},
		{name: "unknown", method: "median", n: 0, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calc, err := NewCalculator(tt.method, tt.n, tt.m)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, calc)
		})
	}
}
