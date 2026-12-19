package battery_observer

import (
	"github.com/funtimecoding/soil/pkg/tool/gobatteryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobatteryd/types/reading"
	"github.com/prometheus/client_golang/prometheus"
	"strconv"
	"strings"
)

func (o *Observer) reading(
	m chan<- prometheus.Metric,
	r *reading.Reading,
) {
	m <- gauge(o.driver, flag(r.DriverConnected), r.Server, r.Battery)
	m <- gauge(o.attached, flag(r.Attached), r.Server, r.Battery)

	if !r.Attached {
		return
	}

	for variable, d := range o.measures {
		v, found := r.Variables[variable]

		if !found {
			continue
		}

		if f, e := strconv.ParseFloat(v, 64); e == nil {
			m <- gauge(d, f, r.Server, r.Battery)
		}
	}

	for word := range strings.FieldsSeq(r.Variables[constant.StatusVariable]) {
		m <- gauge(o.status, 1, r.Server, r.Battery, statusWord(word))
	}

	m <- gauge(
		o.information,
		1,
		r.Server,
		r.Battery,
		strings.TrimSpace(r.Variables[constant.ModelVariable]),
		strings.TrimSpace(r.Variables[constant.ManufacturerVariable]),
		strings.TrimSpace(r.Variables[constant.SerialVariable]),
	)
}
