package finding_observer

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/prometheus/client_golang/prometheus"
)

func (o *Observer) Collect(c chan<- prometheus.Metric) {
	o.mutex.Lock()
	defer o.mutex.Unlock()

	if o.counts == nil {
		return
	}

	for _, kind := range constant.FindingKinds {
		c <- prometheus.MustNewConstMetric(
			o.count,
			prometheus.GaugeValue,
			o.counts[kind],
			kind,
		)
	}
}
