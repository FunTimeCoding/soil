package backup_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/gobackrestd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobackrestd/types/summary"
	"github.com/prometheus/client_golang/prometheus"
	"time"
)

func New(
	latest func(context.Context) ([]*summary.Summary, error),
	interval time.Duration,
	l *logger.Logger,
	r face.Reporter,
) *Observer {
	typeLabels := []string{constant.StanzaLabel, constant.TypeLabel}
	result := &Observer{
		latest: latest,
		status: prometheus.NewDesc(
			constant.StatusMetric,
			constant.StatusHelp,
			[]string{constant.StanzaLabel},
			nil,
		),
		completion: prometheus.NewDesc(
			constant.CompletionMetric,
			constant.CompletionHelp,
			typeLabels,
			nil,
		),
		size: prometheus.NewDesc(
			constant.SizeMetric,
			constant.SizeHelp,
			typeLabels,
			nil,
		),
		repository: prometheus.NewDesc(
			constant.RepositorySizeMetric,
			constant.RepositorySizeHelp,
			typeLabels,
			nil,
		),
		damage: prometheus.NewDesc(
			constant.ErrorMetric,
			constant.ErrorHelp,
			typeLabels,
			nil,
		),
	}
	result.clock = operation_clock.New(
		constant.BackupPollClock,
		result.tick,
		l,
		r,
		interval,
	)

	return result
}
