package metrics

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	OutcomeOK    = "ok"
	OutcomeError = "error"
)

// Collectors are process-wide on the default registry, following the same
// "initialise once, call via package functions" rule as the logger.
var (
	errorsTotal = promauto.NewCounter(prometheus.CounterOpts{Name: "instalker_errors_total"})

	pollsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "poller_polls_total",
	}, []string{"outcome"})
	pollDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "poller_poll_duration_seconds",
		Buckets: prometheus.DefBuckets,
	})
	lastSuccess = promauto.NewGauge(prometheus.GaugeOpts{Name: "poller_last_success_timestamp_seconds"})
	itemsPosted = promauto.NewCounter(prometheus.CounterOpts{Name: "poller_items_posted_total"})

	updatesTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "bot_updates_total",
	}, []string{"handler", "outcome"})
	updateDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "bot_update_duration_seconds",
		Buckets: prometheus.DefBuckets,
	}, []string{"handler"})
)

// ObservePoll records one target poll. A successful poll also moves the
// last-success timestamp.
func ObservePoll(start time.Time, err error) {
	pollsTotal.WithLabelValues(outcome(err)).Inc()
	pollDuration.Observe(time.Since(start).Seconds())

	if err == nil {
		SetLastSuccess(time.Now())
	}
}

// SetLastSuccess publishes when polling last worked. The poller seeds it at
// startup so a fresh process gets a full grace period instead of reading as
// never having succeeded.
func SetLastSuccess(at time.Time) { lastSuccess.Set(float64(at.Unix())) }

// IncItemPosted records a media item successfully sent to Telegram.
func IncItemPosted() { itemsPosted.Inc() }

// IncErrors records an error-level event. Called by the logging hook, not
// directly.
func IncErrors() { errorsTotal.Inc() }

// ObserveUpdate records one handled Telegram update.
func ObserveUpdate(handler string, start time.Time, err error) {
	updatesTotal.WithLabelValues(handler, outcome(err)).Inc()
	updateDuration.WithLabelValues(handler).Observe(time.Since(start).Seconds())
}

// Handler renders every registered collector in Prometheus text format.
func Handler() http.Handler { return promhttp.Handler() }

func outcome(err error) string {
	if err != nil {
		return OutcomeError
	}

	return OutcomeOK
}
