package analytics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var lostClicks = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "clicks_lost_total",
	Help: "Клики, не доставленные в Kafka.",
}, []string{"reason"})

func init() {
	lostClicks.WithLabelValues("buffer_full")
	lostClicks.WithLabelValues("write_error")
}
