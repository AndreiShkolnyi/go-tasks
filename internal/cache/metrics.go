package cache

import "github.com/prometheus/client_golang/prometheus"

var RedisLatency = prometheus.NewHistogramVec(
	prometheus.HistogramOpts{
		Namespace: "api",
		Subsystem: "redis",
		Name:      "request_duration_seconds",
		Help:      "Redis request latency",
		Buckets:   prometheus.DefBuckets,
	},
	[]string{"command"},
)
