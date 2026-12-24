package pause_collector

import (
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/face"
	"github.com/prometheus/client_golang/prometheus"
)

func New(p face.Pauser) *Collector {
	return &Collector{
		pauser: p,
		paused: prometheus.NewDesc(
			constant.PausedMetric,
			constant.PausedHelp,
			nil,
			nil,
		),
		start: prometheus.NewDesc(
			constant.PauseStartMetric,
			constant.PauseStartHelp,
			nil,
			nil,
		),
		end: prometheus.NewDesc(
			constant.PauseEndMetric,
			constant.PauseEndHelp,
			nil,
			nil,
		),
	}
}
