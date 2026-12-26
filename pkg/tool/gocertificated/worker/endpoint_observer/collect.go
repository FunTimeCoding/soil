package endpoint_observer

import (
	"github.com/prometheus/client_golang/prometheus"
	"strconv"
)

func (o *Observer) Collect(c chan<- prometheus.Metric) {
	o.mutex.Lock()
	defer o.mutex.Unlock()

	for _, r := range o.readings {
		label := []string{
			r.endpoint.Target,
			strconv.Itoa(r.endpoint.Port),
			r.endpoint.Certificate,
			r.endpoint.CertificateNamespace,
		}
		answered := len(r.check.Chain) > 0
		c <- gauge(o.answered, truth(answered), label...)

		if !answered {
			continue
		}

		leaf := r.check.Chain[0]
		c <- gauge(o.verified, truth(r.check.Verified()), label...)
		c <- gauge(
			o.expiry,
			float64(leaf.End.Unix()),
			append(label, leaf.Serial)...,
		)
	}
}
