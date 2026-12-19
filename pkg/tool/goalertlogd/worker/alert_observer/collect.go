package alert_observer

import "github.com/prometheus/client_golang/prometheus"

func (o *Observer) Collect(m chan<- prometheus.Metric) {
	o.alerts.Collect(m)
	o.duration.Collect(m)
	o.mutex.Lock()
	defer o.mutex.Unlock()

	if o.last == nil {
		return
	}

	m <- gauge(o.firing, float64(o.last.Firing))
	m <- gauge(o.records, float64(o.last.Total))
	m <- gauge(o.lastPoll, float64(o.observed.Unix()))
}
