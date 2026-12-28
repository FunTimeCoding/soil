package metric

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/metric/constant"
	"github.com/funtimecoding/soil/pkg/metric/peer_collector"
	"github.com/prometheus/client_golang/prometheus"
	"time"
)

func (m *Metric) Workers(workers []face.Worker) {
	ticks := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    constant.ClockTickMetric,
			Help:    constant.ClockTickHelp,
			Buckets: prometheus.ExponentialBuckets(0.001, 2, 16),
		},
		[]string{constant.ClockLabel},
	)
	calls := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    constant.PeerCallMetric,
			Help:    constant.PeerCallHelp,
			Buckets: prometheus.ExponentialBuckets(0.005, 2, 12),
		},
		[]string{constant.PeerLabel},
	)
	m.registry.MustRegister(peer_collector.New(workers), ticks, calls)

	for _, w := range workers {
		if t := ticker(w); t != nil {
			o := ticks.WithLabelValues(t.Name())
			t.ObserveTicks(func(d time.Duration) { o.Observe(d.Seconds()) })
		}

		if p, c := timedPeer(w); c != nil {
			o := calls.WithLabelValues(p.Name())
			c.ObserveCalls(func(d time.Duration) { o.Observe(d.Seconds()) })
		}
	}
}
