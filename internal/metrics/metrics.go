package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// ErrorsTotal counts errors by type (request_error, processing_error, timeout_error).
	ErrorsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "errors_total",
			Help: "Total number of errors by type",
		},
		[]string{"type"},
	)

	// RequestDuration is a histogram of request processing times (in seconds).
	RequestDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "request_duration_seconds",
			Help:    "Duration of request processing in seconds",
			Buckets: []float64{1, 2, 5, 10, 20, 30, 60, 120, 180},
		},
	)

	// RequestsTotal counts incoming requests by endpoint.
	RequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "requests_total",
			Help: "Total number of requests by endpoint",
		},
		[]string{"endpoint"},
	)

	// ClearTotal counts chat clear operations by type.
	ClearTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "clear_total",
			Help: "Total number of clear commands by type",
		},
		[]string{"type"},
	)

	// NewUsersTotal counts new user registrations.
	NewUsersTotal = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "new_users_total",
			Help: "Total number of newly registered users",
		},
	)

	// ContextMessages is a histogram of the number of messages in the processing context.
	ContextMessages = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "context_messages",
			Help:    "Number of messages in the processing context",
			Buckets: []float64{1, 5, 10, 20, 50, 100, 200},
		},
	)
)

// Label value constants — kept in one place to avoid typos.
const (
	RequestError    = "request_error"
	ProcessingError = "processing_error"
	TimeoutError    = "timeout_error"

	EndpointRegister = "register"
	EndpointMessage  = "message"
	EndpointClear    = "clear"

	ClearType    = "clear"
	ClearYesType = "clear_yes"
)

// InitLabels pre-initializes all known label combinations so that
// Prometheus returns zero (rather than no data) for counters that
// have not been incremented yet. Without this, increase() on a freshly
// started service would show no data until the second scrape.
func InitLabels() {
	ErrorsTotal.WithLabelValues(RequestError)
	ErrorsTotal.WithLabelValues(ProcessingError)
	ErrorsTotal.WithLabelValues(TimeoutError)

	RequestsTotal.WithLabelValues(EndpointRegister)
	RequestsTotal.WithLabelValues(EndpointMessage)
	RequestsTotal.WithLabelValues(EndpointClear)

	ClearTotal.WithLabelValues(ClearType)
	ClearTotal.WithLabelValues(ClearYesType)
}
