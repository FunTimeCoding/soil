package workflow_observer

import "github.com/prometheus/client_golang/prometheus"

func (o *Observer) Collect(m chan<- prometheus.Metric) {
	o.mutex.Lock()
	defer o.mutex.Unlock()

	for k, r := range o.last {
		m <- prometheus.MustNewConstMetric(
			o.status,
			prometheus.GaugeValue,
			1,
			o.owner,
			k.Repository,
			k.Workflow,
			k.Branch,
			r.Conclusion,
		)
	}
}
