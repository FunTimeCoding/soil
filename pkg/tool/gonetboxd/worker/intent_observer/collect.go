package intent_observer

import "github.com/prometheus/client_golang/prometheus"

func (o *Observer) Collect(m chan<- prometheus.Metric) {
	o.mutex.Lock()
	defer o.mutex.Unlock()

	for _, i := range o.last {
		m <- prometheus.MustNewConstMetric(
			o.status,
			prometheus.GaugeValue,
			1,
			i.Kind,
			i.Name,
			i.Status,
		)
	}
}
