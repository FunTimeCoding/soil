package worker

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/collector"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/sample"
	"github.com/funtimecoding/soil/pkg/worker"
	"github.com/prometheus/client_golang/prometheus"
	"time"
)

func New(
	refresh func(context.Context) []*sample.Sample,
	interval time.Duration,
	registry *prometheus.Registry,
	l *logger.Logger,
	r face.Reporter,
) *Worker {
	result := &Worker{
		refresh:   refresh,
		collector: collector.New(registry),
		log:       l,
		reporter:  r,
	}
	result.clock = worker.New(result.tick, l, r, interval)

	return result
}
