package intent_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/types/intent"
	"github.com/prometheus/client_golang/prometheus"
	"time"
)

func New(
	intents func(context.Context) ([]*intent.Intent, error),
	interval time.Duration,
	l *logger.Logger,
	r face.Reporter,
) *Observer {
	result := &Observer{
		intents: intents,
		status: prometheus.NewDesc(
			constant.StatusMetric,
			constant.StatusHelp,
			[]string{
				constant.KindLabel,
				constant.NameLabel,
				constant.StatusLabel,
			},
			nil,
		),
	}
	result.clock = operation_clock.New(
		constant.IntentPollClock,
		result.tick,
		l,
		r,
		interval,
	)

	return result
}
