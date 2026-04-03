package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParse_Defaults(t *testing.T) {
	cfg, err := parse("test-version", nil)

	require.NoError(t, err)
	assert.Equal(t, 50051, cfg.GRPCPort)
	assert.Equal(t, 9090, cfg.MetricsPort)
	assert.Equal(t, "postgres://rates:rates@localhost:5432/rates?sslmode=disable", cfg.DatabaseDSN)
	assert.Equal(t, "https://grinex.io", cfg.GrinexBaseURL)
	assert.Equal(t, "topN", cfg.DefaultMethod)
	assert.Equal(t, uint32(0), cfg.DefaultN)
	assert.Equal(t, uint32(0), cfg.DefaultM)
	assert.Equal(t, "localhost:4317", cfg.OTLPEndpoint)
	assert.Equal(t, "info", cfg.LogLevel)
	assert.Equal(t, "test-version", cfg.Version)
}

func TestParse_Flags(t *testing.T) {
	args := []string{
		"--grpc-port=8080",
		"--default-method=avgNM",
		"--default-n=1",
		"--default-m=5",
		"--log-level=debug",
	}

	cfg, err := parse("v1", args)

	require.NoError(t, err)
	assert.Equal(t, 8080, cfg.GRPCPort)
	assert.Equal(t, "avgNM", cfg.DefaultMethod)
	assert.Equal(t, uint32(1), cfg.DefaultN)
	assert.Equal(t, uint32(5), cfg.DefaultM)
	assert.Equal(t, "debug", cfg.LogLevel)
}

func TestParse_EnvOverridesFlags(t *testing.T) {
	t.Setenv("GRPC_PORT", "9999")
	t.Setenv("DATABASE_DSN", "postgres://custom:custom@db:5432/custom")
	t.Setenv("DEFAULT_METHOD", "avgNM")
	t.Setenv("DEFAULT_N", "1")
	t.Setenv("DEFAULT_M", "5")
	t.Setenv("LOG_LEVEL", "debug")

	cfg, err := parse("v1", []string{"--grpc-port=8080"})

	require.NoError(t, err)
	// Env should override flag value.
	assert.Equal(t, 9999, cfg.GRPCPort)
	assert.Equal(t, "postgres://custom:custom@db:5432/custom", cfg.DatabaseDSN)
}

func TestParse_ValidationError_InvalidMethod(t *testing.T) {
	_, err := parse("v1", []string{"--default-method=median"})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid default-method")
}

func TestParse_ValidationError_InvalidPort(t *testing.T) {
	t.Setenv("GRPC_PORT", "-1")

	_, err := parse("v1", nil)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid grpc-port")
}

func TestParse_ValidationError_AvgNM_NGreaterThanM(t *testing.T) {
	_, err := parse("v1", []string{"--default-method=avgNM", "--default-n=5", "--default-m=2"})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "default-n")
}

func TestParse_InvalidFlag(t *testing.T) {
	_, err := parse("v1", []string{"--nonexistent-flag=foo"})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "parse flags")
}

func TestParse_InvalidEnvValue(t *testing.T) {
	t.Setenv("GRPC_PORT", "not_a_number")

	_, err := parse("v1", nil)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid GRPC_PORT")
}

func TestParse_InvalidEnvTimeout(t *testing.T) {
	t.Setenv("GRINEX_TIMEOUT", "abc")

	_, err := parse("v1", nil)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid GRINEX_TIMEOUT")
}
