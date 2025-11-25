package observability

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// RequestCount tracks the number of rate limit checks.
	RequestCount = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "adrlg_requests_total",
		Help: "The total number of rate limit checks",
	}, []string{"key", "result", "node_id"})

	// QuotaUsage tracks the current usage of a key.
	QuotaUsage = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "adrlg_quota_usage",
		Help: "The current usage of a key",
	}, []string{"key", "node_id"})

	// GlobalLimit tracks the current global limit for a key.
	GlobalLimit = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "adrlg_global_limit",
		Help: "The current global limit for a key",
	}, []string{"key"})

	// RebalanceDuration tracks how long the rebalance logic takes.
	RebalanceDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "adrlg_rebalance_duration_seconds",
		Help:    "Time taken to rebalance quotas",
		Buckets: prometheus.DefBuckets,
	})
)
