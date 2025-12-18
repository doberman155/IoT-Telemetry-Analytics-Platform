package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// HTTPMetrics holds HTTP-related Prometheus metrics
type HTTPMetrics struct {
	RequestsTotal    prometheus.Counter
	RequestDuration  prometheus.Histogram
	RequestsInFlight prometheus.Gauge
	RequestErrors    prometheus.Counter
}

// DatabaseMetrics holds database-related metrics
type DatabaseMetrics struct {
	QueryDuration     prometheus.Histogram
	QueryErrors       prometheus.Counter
	ConnectionsActive prometheus.Gauge
}

// KafkaMetrics holds Kafka-related metrics
type KafkaMetrics struct {
	MessagesProduced prometheus.Counter
	MessagesConsumed prometheus.Counter
	ProduceLag       prometheus.Histogram
	ConsumerLag      prometheus.Gauge
	ProduceErrors    prometheus.Counter
	ConsumeErrors    prometheus.Counter
}

// GRPCMetrics holds gRPC-related metrics
type GRPCMetrics struct {
	RequestsTotal   prometheus.Counter
	RequestDuration prometheus.Histogram
	RequestErrors   prometheus.Counter
}

// Metrics aggregates all metrics
type Metrics struct {
	HTTP     HTTPMetrics
	Database DatabaseMetrics
	Kafka    KafkaMetrics
	GRPC     GRPCMetrics
}

// NewMetrics initializes all Prometheus metrics
func NewMetrics() *Metrics {
	return &Metrics{
		HTTP: HTTPMetrics{
			RequestsTotal: promauto.NewCounter(prometheus.CounterOpts{
				Name: "http_requests_total",
				Help: "Total number of HTTP requests",
			}),
			RequestDuration: promauto.NewHistogram(prometheus.HistogramOpts{
				Name:    "http_request_duration_seconds",
				Help:    "HTTP request duration in seconds",
				Buckets: prometheus.DefBuckets,
			}),
			RequestsInFlight: promauto.NewGauge(prometheus.GaugeOpts{
				Name: "http_requests_in_flight",
				Help: "Number of HTTP requests currently being processed",
			}),
			RequestErrors: promauto.NewCounter(prometheus.CounterOpts{
				Name: "http_request_errors_total",
				Help: "Total number of HTTP request errors",
			}),
		},
		Database: DatabaseMetrics{
			QueryDuration: promauto.NewHistogram(prometheus.HistogramOpts{
				Name:    "db_query_duration_seconds",
				Help:    "Database query duration in seconds",
				Buckets: prometheus.DefBuckets,
			}),
			QueryErrors: promauto.NewCounter(prometheus.CounterOpts{
				Name: "db_query_errors_total",
				Help: "Total number of database query errors",
			}),
			ConnectionsActive: promauto.NewGauge(prometheus.GaugeOpts{
				Name: "db_connections_active",
				Help: "Number of active database connections",
			}),
		},
		Kafka: KafkaMetrics{
			MessagesProduced: promauto.NewCounter(prometheus.CounterOpts{
				Name: "kafka_messages_produced_total",
				Help: "Total number of messages produced to Kafka",
			}),
			MessagesConsumed: promauto.NewCounter(prometheus.CounterOpts{
				Name: "kafka_messages_consumed_total",
				Help: "Total number of messages consumed from Kafka",
			}),
			ProduceLag: promauto.NewHistogram(prometheus.HistogramOpts{
				Name:    "kafka_produce_lag_seconds",
				Help:    "Kafka produce lag in seconds",
				Buckets: prometheus.DefBuckets,
			}),
			ConsumerLag: promauto.NewGauge(prometheus.GaugeOpts{
				Name: "kafka_consumer_lag",
				Help: "Kafka consumer lag (offset)",
			}),
			ProduceErrors: promauto.NewCounter(prometheus.CounterOpts{
				Name: "kafka_produce_errors_total",
				Help: "Total number of Kafka produce errors",
			}),
			ConsumeErrors: promauto.NewCounter(prometheus.CounterOpts{
				Name: "kafka_consume_errors_total",
				Help: "Total number of Kafka consume errors",
			}),
		},
		GRPC: GRPCMetrics{
			RequestsTotal: promauto.NewCounter(prometheus.CounterOpts{
				Name: "grpc_requests_total",
				Help: "Total number of gRPC requests",
			}),
			RequestDuration: promauto.NewHistogram(prometheus.HistogramOpts{
				Name:    "grpc_request_duration_seconds",
				Help:    "gRPC request duration in seconds",
				Buckets: prometheus.DefBuckets,
			}),
			RequestErrors: promauto.NewCounter(prometheus.CounterOpts{
				Name: "grpc_request_errors_total",
				Help: "Total number of gRPC request errors",
			}),
		},
	}
}
