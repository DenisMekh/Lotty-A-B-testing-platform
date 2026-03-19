package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	HTTPRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	HTTPRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)

	DecideRequestsTotal = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "lotty_decide_requests_total",
			Help: "Количество вызовов /decide",
		},
	)

	EventsProcessedTotal = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "lotty_events_processed_total",
			Help: "Количество обработанных событий",
		},
	)

	GuardrailTriggersTotal = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "lotty_guardrail_triggers_total",
			Help: "Количество срабатываний guardrails",
		},
	)
)

func init() {
	prometheus.MustRegister(
		HTTPRequestsTotal,
		HTTPRequestDuration,
		DecideRequestsTotal,
		EventsProcessedTotal,
		GuardrailTriggersTotal,
	)
}
