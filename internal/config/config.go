// Package config handles application configuration via CLI flags and environment variables.
package config

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds all application configuration parameters.
type Config struct {
	GRPCPort    int
	MetricsPort int

	DatabaseDSN string

	GrinexBaseURL string
	GrinexTimeout time.Duration

	DefaultMethod string
	DefaultN      uint32
	DefaultM      uint32

	OTLPEndpoint string
	OTLPInsecure bool
	LogLevel     string

	MigrationsDir string

	Version string
}

// Load parses configuration from os.Args and environment variables.
// Environment variables take precedence over flags.
func Load(version string) (*Config, error) {
	return parse(version, os.Args[1:])
}

// parse is the testable core that accepts explicit CLI args.
func parse(version string, args []string) (*Config, error) {
	cfg := &Config{Version: version}

	fs := flag.NewFlagSet("ratesd", flag.ContinueOnError)

	fs.IntVar(&cfg.GRPCPort, "grpc-port", 50051, "gRPC server port")
	fs.IntVar(&cfg.MetricsPort, "metrics-port", 9090, "Prometheus metrics port")
	fs.StringVar(&cfg.DatabaseDSN, "database-dsn", "postgres://rates:rates@localhost:5432/rates?sslmode=disable", "PostgreSQL connection string")
	fs.StringVar(&cfg.GrinexBaseURL, "grinex-base-url", "https://grinex.io", "Grinex API base URL")

	var grinexTimeout time.Duration
	fs.DurationVar(&grinexTimeout, "grinex-timeout", 10*time.Second, "Grinex API request timeout")

	fs.StringVar(&cfg.DefaultMethod, "default-method", "topN", "Default price calculation method (topN or avgNM)")

	var defaultN, defaultM uint
	fs.UintVar(&defaultN, "default-n", 0, "Default N parameter for price calculation")
	fs.UintVar(&defaultM, "default-m", 0, "Default M parameter for avgNM calculation")

	fs.StringVar(&cfg.OTLPEndpoint, "otlp-endpoint", "localhost:4317", "OpenTelemetry OTLP gRPC endpoint")
	fs.BoolVar(&cfg.OTLPInsecure, "otlp-insecure", true, "Use insecure connection for OTLP exporter")
	fs.StringVar(&cfg.LogLevel, "log-level", "info", "Log level (debug, info, warn, error)")
	fs.StringVar(&cfg.MigrationsDir, "migrations-dir", "migrations", "Path to SQL migration files")

	if err := fs.Parse(args); err != nil {
		return nil, fmt.Errorf("parse flags: %w", err)
	}

	cfg.GrinexTimeout = grinexTimeout
	cfg.DefaultN = uint32(defaultN)
	cfg.DefaultM = uint32(defaultM)

	// Environment variables override flags.
	// Parse errors are returned, not silently ignored.
	if v := os.Getenv("GRPC_PORT"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil {
			return nil, fmt.Errorf("invalid GRPC_PORT %q: %w", v, err)
		}
		cfg.GRPCPort = p
	}
	if v := os.Getenv("METRICS_PORT"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil {
			return nil, fmt.Errorf("invalid METRICS_PORT %q: %w", v, err)
		}
		cfg.MetricsPort = p
	}
	if v := os.Getenv("DATABASE_DSN"); v != "" {
		cfg.DatabaseDSN = v
	}
	if v := os.Getenv("GRINEX_BASE_URL"); v != "" {
		cfg.GrinexBaseURL = v
	}
	if v := os.Getenv("GRINEX_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return nil, fmt.Errorf("invalid GRINEX_TIMEOUT %q: %w", v, err)
		}
		cfg.GrinexTimeout = d
	}
	if v := os.Getenv("DEFAULT_METHOD"); v != "" {
		cfg.DefaultMethod = v
	}
	if v := os.Getenv("DEFAULT_N"); v != "" {
		n, err := strconv.ParseUint(v, 10, 32)
		if err != nil {
			return nil, fmt.Errorf("invalid DEFAULT_N %q: %w", v, err)
		}
		cfg.DefaultN = uint32(n)
	}
	if v := os.Getenv("DEFAULT_M"); v != "" {
		m, err := strconv.ParseUint(v, 10, 32)
		if err != nil {
			return nil, fmt.Errorf("invalid DEFAULT_M %q: %w", v, err)
		}
		cfg.DefaultM = uint32(m)
	}
	if v := os.Getenv("OTLP_ENDPOINT"); v != "" {
		cfg.OTLPEndpoint = v
	}
	if v := os.Getenv("OTLP_INSECURE"); v != "" {
		cfg.OTLPInsecure = v == "true" || v == "1"
	}
	if v := os.Getenv("LOG_LEVEL"); v != "" {
		cfg.LogLevel = v
	}
	if v := os.Getenv("MIGRATIONS_DIR"); v != "" {
		cfg.MigrationsDir = v
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) validate() error {
	var errs []error

	if c.GRPCPort < 1 || c.GRPCPort > 65535 {
		errs = append(errs, fmt.Errorf("invalid grpc-port: %d", c.GRPCPort))
	}
	if c.MetricsPort < 1 || c.MetricsPort > 65535 {
		errs = append(errs, fmt.Errorf("invalid metrics-port: %d", c.MetricsPort))
	}
	if c.DatabaseDSN == "" {
		errs = append(errs, fmt.Errorf("database-dsn is required"))
	}
	if c.DefaultMethod != "topN" && c.DefaultMethod != "avgNM" {
		errs = append(errs, fmt.Errorf("invalid default-method: %q (must be topN or avgNM)", c.DefaultMethod))
	}
	if c.DefaultMethod == "avgNM" && c.DefaultN > c.DefaultM {
		errs = append(errs, fmt.Errorf("default-n (%d) must be <= default-m (%d) for avgNM", c.DefaultN, c.DefaultM))
	}

	return errors.Join(errs...)
}
