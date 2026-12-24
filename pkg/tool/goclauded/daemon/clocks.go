package daemon

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/option"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/cruise"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/decision_queue"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/document"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/memory"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/roster"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/search"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/transcript"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/usage"
)

func clocks(
	v *roster.Service,
	t *transcript.Service,
	c *cruise.Service,
	y *memory.Service,
	u *usage.Service,
	x *search.Service,
	d *document.Service,
	q *decision_queue.Service,
	o *option.Option,
	l *logger.Logger,
	r face.Reporter,
) []face.Worker {
	result := []face.Worker{
		operation_clock.NewOnce(t.Warm, l, r),
		operation_clock.NewOnce(x.Backfill, l, r),
		operation_clock.New(d.Reconcile, l, r, constant.ReconcileInterval),
		operation_clock.New(q.PulseInputs, l, r, constant.BatchInterval),
		operation_clock.New(
			v.RunTimeoutSweep,
			l,
			r,
			constant.TimeoutSweepInterval,
		).WithDelayedStart(),
		operation_clock.New(y.PollMemory, l, r, constant.MemoryPollInterval),
		operation_clock.New(
			y.DeliverImpressions,
			l,
			r,
			constant.ImpressionInterval,
		),
		operation_clock.New(c.Release, l, r, constant.CruiseInterval),
		operation_clock.New(
			t.RefreshReports,
			l,
			r,
			constant.ReportInterval,
		).WithDelayedStart(),
	}

	if o.MonitorUsage {
		result = append(
			result,
			operation_clock.New(u.PollUsage, l, r, constant.UsagePollInterval),
		)
	}

	if o.UtilizationFallback {
		result = append(
			result,
			operation_clock.New(
				u.PollUtilization,
				l,
				r,
				constant.UtilizationPollInterval,
			),
		)
	}

	return result
}
