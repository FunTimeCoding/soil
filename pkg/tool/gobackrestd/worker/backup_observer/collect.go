package backup_observer

import "github.com/prometheus/client_golang/prometheus"

func (o *Observer) Collect(m chan<- prometheus.Metric) {
	o.mutex.Lock()
	defer o.mutex.Unlock()

	for _, s := range o.last {
		m <- gauge(o.status, float64(s.Status), s.Stanza)

		for kind, b := range s.Latest {
			m <- gauge(o.completion, float64(b.Timestamp.Stop), s.Stanza, kind)
			m <- gauge(o.size, float64(b.Size.Database), s.Stanza, kind)
			m <- gauge(
				o.repository,
				float64(b.Size.Repository.Size),
				s.Stanza,
				kind,
			)
			m <- gauge(o.damage, flag(b.Error), s.Stanza, kind)
		}
	}
}
