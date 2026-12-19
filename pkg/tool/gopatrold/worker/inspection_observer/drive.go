package inspection_observer

import (
	"github.com/funtimecoding/soil/pkg/smartctl/response"
	"github.com/prometheus/client_golang/prometheus"
)

func (o *Observer) drive(
	m chan<- prometheus.Metric,
	instance string,
	r *response.Report,
) {
	labels := []string{instance, r.Device.Name, r.ModelName}

	if r.Status != nil {
		m <- gauge(o.passed, flag(r.Status.Passed), labels...)
	}

	if r.Temperature != nil {
		m <- gauge(o.temperature, float64(r.Temperature.Current), labels...)
	}

	if h := r.Health; h != nil {
		m <- gauge(o.warning, float64(h.CriticalWarning), labels...)
		m <- gauge(o.spare, float64(h.AvailableSpare), labels...)
		m <- gauge(o.used, float64(h.PercentageUsed), labels...)
		m <- gauge(o.media, float64(h.MediaErrors), labels...)
	}
}
