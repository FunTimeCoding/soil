package battery_observer

import "github.com/prometheus/client_golang/prometheus"

func (o *Observer) Collect(m chan<- prometheus.Metric) {
	o.mutex.Lock()
	defer o.mutex.Unlock()

	if o.last == nil {
		return
	}

	for server, reachable := range o.last.Reachable {
		m <- gauge(o.reachable, flag(reachable), server)
	}

	for _, r := range o.last.Readings {
		o.reading(m, r)
	}
}
