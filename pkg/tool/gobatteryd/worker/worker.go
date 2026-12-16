package worker

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobatteryd/types/poll"
	"github.com/funtimecoding/soil/pkg/worker"
	"github.com/prometheus/client_golang/prometheus"
)

type Worker struct {
	read        func(context.Context) *poll.Poll
	measures    map[string]*prometheus.GaugeVec
	status      *prometheus.GaugeVec
	information *prometheus.GaugeVec
	attached    *prometheus.GaugeVec
	driver      *prometheus.GaugeVec
	reachable   *prometheus.GaugeVec
	clock       *worker.Worker
}
