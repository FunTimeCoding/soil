package inspection_observer

import "github.com/prometheus/client_golang/prometheus"

func (o *Observer) Describe(d chan<- *prometheus.Desc) {
	for _, v := range []*prometheus.Desc{
		o.reached,
		o.required,
		o.active,
		o.failed,
		o.rebuilding,
		o.passed,
		o.temperature,
		o.warning,
		o.spare,
		o.used,
		o.media,
	} {
		d <- v
	}
}
