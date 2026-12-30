package service_tester

import (
	metric "github.com/funtimecoding/soil/pkg/prometheus/face"
	"github.com/funtimecoding/soil/pkg/service_concern/face"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/option"
)

func (o *Tester) daemonOption() *option.Dashboard {
	result := option.New()
	result.Board = o.board
	result.LitePath = o.litePath
	result.Prometheus = func() metric.PrometheusClient { return o.Prometheus }
	result.Concern = func() face.ConcernClient { return o.Concern }

	return result
}
