package metric

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"

func (m *Metric) SetResting(dependencies []*dependency.Dependency) {
	m.resting.Reset()

	for _, d := range dependencies {
		held := 0.0

		if d.Resting {
			held = 1
		}

		m.resting.WithLabelValues(d.Job, d.Peer, d.PlaceName).Set(held)
	}
}
