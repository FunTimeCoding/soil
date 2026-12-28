package seal_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/openbao/status"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
	"github.com/prometheus/client_golang/prometheus"
)

func New(
	s func(context.Context) (*status.Status, error),
	l *logger.Logger,
	r face.Reporter,
) *Observer {
	result := &Observer{
		status: s,
		sealed: prometheus.NewDesc(
			constant.SealedGauge,
			constant.SealedHelp,
			nil,
			nil,
		),
		reachable: prometheus.NewDesc(
			constant.ReachableGauge,
			constant.ReachableHelp,
			nil,
			nil,
		),
	}
	result.clock = operation_clock.New(
		constant.SealPollClock,
		result.tick,
		l,
		r,
		constant.WatchInterval)

	return result
}
