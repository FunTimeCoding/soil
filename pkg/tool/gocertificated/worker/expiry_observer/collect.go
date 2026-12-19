package expiry_observer

import "github.com/prometheus/client_golang/prometheus"

func (o *Observer) Collect(c chan<- prometheus.Metric) {
	o.mutex.Lock()
	defer o.mutex.Unlock()

	for _, r := range o.records {
		c <- prometheus.MustNewConstMetric(
			o.expiry,
			prometheus.GaugeValue,
			float64(r.End.Unix()),
			r.Serial,
			r.CommonName,
			r.Issuer,
			r.Kind,
		)
	}
}
