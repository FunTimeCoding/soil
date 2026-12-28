package expiry_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
	"github.com/prometheus/client_golang/prometheus"
	"time"
)

func New(
	live func(context.Context) ([]record.Record, error),
	interval time.Duration,
	l *logger.Logger,
	r face.Reporter,
) *Observer {
	result := &Observer{
		live: live,
		expiry: prometheus.NewDesc(
			constant.IssuedMetric,
			constant.IssuedHelp,
			[]string{
				constant.SerialLabel,
				constant.SubjectLabel,
				constant.AuthorityLabel,
				constant.KindLabel,
			},
			nil,
		),
	}
	result.clock = operation_clock.New(
		constant.ExpiryPollClock,
		result.tick,
		l,
		r,
		interval,
	)

	return result
}
