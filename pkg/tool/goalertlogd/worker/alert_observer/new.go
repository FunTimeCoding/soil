package alert_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/outcome"
	"github.com/funtimecoding/soil/pkg/tool/goalertlogd/constant"
	"github.com/prometheus/client_golang/prometheus"
	"time"
)

func New(
	record func(context.Context) (*outcome.Outcome, error),
	interval time.Duration,
	l *logger.Logger,
	r face.Reporter,
) *Observer {
	result := &Observer{
		record: record,
		logger: l,
		alerts: prometheus.NewCounter(
			prometheus.CounterOpts{
				Name: constant.AlertsMetric,
				Help: constant.AlertsHelp,
			},
		),
		duration: prometheus.NewHistogram(
			prometheus.HistogramOpts{
				Name:    constant.PollDurationMetric,
				Help:    constant.PollDurationHelp,
				Buckets: prometheus.DefBuckets,
			},
		),
		firing: prometheus.NewDesc(
			constant.FiringMetric,
			constant.FiringHelp,
			nil,
			nil,
		),
		records: prometheus.NewDesc(
			constant.RecordsMetric,
			constant.RecordsHelp,
			nil,
			nil,
		),
		lastPoll: prometheus.NewDesc(
			constant.LastPollMetric,
			constant.LastPollHelp,
			nil,
			nil,
		),
	}
	result.clock = operation_clock.New(
		constant.AlertPollClock,
		result.tick,
		l,
		r,
		interval,
	)

	return result
}
