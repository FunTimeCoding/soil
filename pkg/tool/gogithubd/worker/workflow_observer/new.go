package workflow_observer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/github/run"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/gogithubd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogithubd/types/run_key"
	"github.com/prometheus/client_golang/prometheus"
	"time"
)

func New(
	latest func(context.Context) (map[run_key.Key]*run.Run, error),
	owner string,
	interval time.Duration,
	l *logger.Logger,
	r face.Reporter,
) *Observer {
	result := &Observer{
		latest: latest,
		owner:  owner,
		status: prometheus.NewDesc(
			constant.RunStatusMetric,
			constant.RunStatusHelp,
			[]string{
				constant.OwnerLabel,
				constant.RepositoryLabel,
				constant.WorkflowLabel,
				constant.BranchLabel,
				constant.ConclusionLabel,
			},
			nil,
		),
	}
	result.clock = operation_clock.New(
		constant.WorkflowPollClock,
		result.tick,
		l,
		r,
		interval,
	)

	return result
}
