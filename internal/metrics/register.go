package metrics

import (
	"github.com/AndreiShkolnyi/crud-api/internal/cache"
	"github.com/prometheus/client_golang/prometheus"
)

func Register() {
	prometheus.MustRegister(
		httpRequestsTotal,
		httpActiveRequests,
		httpRequestDuration,
		cache.RedisLatency,
	)
}
