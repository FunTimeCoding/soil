package seal_observer

import "github.com/prometheus/client_golang/prometheus"

func (o *Observer) Collect(c chan<- prometheus.Metric) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	c <- prometheus.MustNewConstMetric(
		o.sealed,
		prometheus.GaugeValue,
		gaugeValue(o.isSealed),
	)
	c <- prometheus.MustNewConstMetric(
		o.reachable,
		prometheus.GaugeValue,
		gaugeValue(o.isReached),
	)
}
