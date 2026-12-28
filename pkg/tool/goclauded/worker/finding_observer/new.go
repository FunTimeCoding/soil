package finding_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/finding"
	"github.com/prometheus/client_golang/prometheus"
	"time"
)

func New(
	findings func(context.Context) ([]*finding.Finding, error),
	interval time.Duration,
	l *logger.Logger,
	r face.Reporter,
) *Observer {
	result := &Observer{
		findings: findings,
		count: prometheus.NewDesc(
			constant.FindingsMetric,
			constant.FindingsHelp,
			[]string{constant.Kind},
			nil,
		),
	}
	result.clock = operation_clock.New(
		constant.FindingReadClock,
		result.tick,
		l,
		r,
		interval,
	)

	return result
}
