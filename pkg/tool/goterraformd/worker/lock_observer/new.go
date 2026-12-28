package lock_observer

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/constant"
	"github.com/prometheus/client_golang/prometheus"
	"time"
)

func New(
	read Read,
	interval time.Duration,
	l *logger.Logger,
	r face.Reporter,
) *Observer {
	result := &Observer{
		read: read,
		locked: prometheus.NewDesc(
			constant.LockedMetric,
			constant.LockedHelp,
			nil,
			nil,
		),
		age: prometheus.NewDesc(
			constant.LockAgeMetric,
			constant.LockAgeHelp,
			nil,
			nil,
		),
		seen: prometheus.NewDesc(
			constant.ObservedMetric,
			constant.ObservedHelp,
			nil,
			nil,
		),
	}
	result.clock = operation_clock.New(
		constant.LockPollClock,
		result.tick,
		l,
		r,
		interval,
	)

	return result
}
