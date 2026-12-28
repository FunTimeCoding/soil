package source_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/metric"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/outcome"
	"github.com/prometheus/client_golang/prometheus"
	"time"
)

func New(
	collect func(context.Context) ([]*outcome.Outcome, error),
	interval time.Duration,
	l *logger.Logger,
	m *metric.Metric,
	r face.Reporter,
) *Observer {
	source := []string{constant.MetricSourceLabel}
	result := &Observer{
		collect:   collect,
		metric:    m,
		logger:    l,
		leases:    map[string]int{},
		workloads: map[string]int{},
		endpoints: map[string]int{},
		leaseCount: prometheus.NewDesc(
			constant.LeasesMetric,
			constant.LeasesHelp,
			source,
			nil,
		),
		workloadCount: prometheus.NewDesc(
			constant.WorkloadsMetric,
			constant.WorkloadsHelp,
			source,
			nil,
		),
		endpointCount: prometheus.NewDesc(
			constant.CertificateEndpointsMetric,
			constant.CertificateEndpointsHelp,
			source,
			nil,
		),
	}
	result.clock = operation_clock.New(
		constant.SourcePollClock,
		result.tick,
		l,
		r,
		interval,
	)

	return result
}
