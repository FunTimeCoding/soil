package metric

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"

func (m *Metric) SetPowerState(
	host string,
	state string,
) {
	for _, s := range constant.PowerStates {
		held := 0.0

		if s == state {
			held = 1
		}

		m.powerState.WithLabelValues(host, s).Set(held)
	}
}
