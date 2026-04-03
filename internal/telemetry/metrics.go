package telemetry

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Metrics holds application-level Prometheus metrics.
type Metrics struct {
	RatesFetchedTotal   prometheus.Counter
	RatesFetchDuration  prometheus.Histogram
	GrinexRequestErrors prometheus.Counter

	Registry *prometheus.Registry
}

// NewMetrics creates and registers application metrics with a new registry.
func NewMetrics() *Metrics {
	reg := prometheus.NewRegistry()
	factory := promauto.With(reg)

	return &Metrics{
		Registry: reg,
		RatesFetchedTotal: factory.NewCounter(prometheus.CounterOpts{
			Namespace: "ratesd",
			Name:      "rates_fetched_total",
			Help:      "Total number of rates fetched and saved.",
		}),
		RatesFetchDuration: factory.NewHistogram(prometheus.HistogramOpts{
			Namespace: "ratesd",
			Name:      "rates_fetch_duration_seconds",
			Help:      "Duration of the full GetRates flow (fetch + calculate + save).",
			Buckets:   prometheus.DefBuckets,
		}),
		GrinexRequestErrors: factory.NewCounter(prometheus.CounterOpts{
			Namespace: "ratesd",
			Name:      "grinex_request_errors_total",
			Help:      "Total number of failed HTTP requests to Grinex API.",
		}),
	}
}
