package metric

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"

func (m *Metric) SetPresence(
	place string,
	state string,
) {
	for _, s := range constant.PresenceStates {
		held := 0.0

		if s == state {
			held = 1
		}

		m.presence.WithLabelValues(place, s).Set(held)
	}
}
