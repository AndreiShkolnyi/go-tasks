package metrics

import "github.com/prometheus/client_golang/prometheus"

var redisLatency = prometheus.NewHistogram(
	prometheus.HistogramOpts{
		Name:    "redis_command_duration_seconds",
		Help:    "Redis command latency",
		Buckets: prometheus.DefBuckets,
	},
)
