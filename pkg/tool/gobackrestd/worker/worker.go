package worker

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/linux/systemd/show"
	"github.com/funtimecoding/soil/pkg/tool/gobackrestd/types/summary"
	"github.com/funtimecoding/soil/pkg/worker"
	"github.com/prometheus/client_golang/prometheus"
)

type Worker struct {
	latest     func(context.Context) ([]*summary.Summary, error)
	runs       func(context.Context) (map[string]*show.Result, error)
	status     *prometheus.GaugeVec
	completion *prometheus.GaugeVec
	size       *prometheus.GaugeVec
	repository *prometheus.GaugeVec
	damage     *prometheus.GaugeVec
	failed     *prometheus.GaugeVec
	end        *prometheus.GaugeVec
	clock      *worker.Worker
}
