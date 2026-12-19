package inspection_observer

import "github.com/prometheus/client_golang/prometheus"

func (o *Observer) Collect(m chan<- prometheus.Metric) {
	o.mutex.Lock()
	defer o.mutex.Unlock()

	for _, i := range o.last {
		n := i.Instance
		m <- gauge(o.reached, flag(i.Reached), n)

		for _, a := range i.Arrays {
			m <- gauge(o.required, float64(a.Required), n, a.Name)
			m <- gauge(o.active, float64(a.Active), n, a.Name)
			m <- gauge(o.failed, float64(a.Failed), n, a.Name)
			m <- gauge(o.rebuilding, flag(a.Rebuilding), n, a.Name)
		}

		for _, d := range i.Drives {
			o.drive(m, n, d)
		}
	}
}
