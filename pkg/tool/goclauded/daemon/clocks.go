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
		operation_clock.NewOnce(constant.TranscriptWarmClock, t.Warm, l, r),
		operation_clock.NewOnce(constant.SearchBackfillClock, x.Backfill, l, r),
		operation_clock.New(
			constant.ReconciliationClock,
			d.Reconcile,
			l,
			r,
			constant.ReconcileInterval,
		),
		operation_clock.New(
			constant.InputPulseClock,
			q.PulseInputs,
			l,
			r,
			constant.BatchInterval,
		),
		operation_clock.New(
			constant.TimeoutSweepClock,
			v.RunTimeoutSweep,
			l,
			r,
			constant.TimeoutSweepInterval,
		).WithDelayedStart(),
		operation_clock.New(
			constant.MemoryPollClock,
			y.PollMemory,
			l,
			r,
			constant.MemoryPollInterval,
		),
		operation_clock.New(
			constant.ImpressionDeliveryClock,
			y.DeliverImpressions,
			l,
			r,
			constant.ImpressionInterval,
		),
		operation_clock.New(
			constant.CruiseReleaseClock,
			c.Release,
			l,
			r,
			constant.CruiseInterval,
		),
		operation_clock.New(
			constant.ReportRefreshClock,
			t.RefreshReports,
			l,
			r,
			constant.ReportInterval,
		).WithDelayedStart(),
	}

	if o.MonitorUsage {
		result = append(
			result,
			operation_clock.New(
				constant.UsagePollClock,
				u.PollUsage,
				l,
				r,
				constant.UsagePollInterval,
			),
		)
	}

	if o.UtilizationFallback {
		result = append(
			result,
			operation_clock.New(
				constant.UtilizationPollClock,
				u.PollUtilization,
				l,
				r,
				constant.UtilizationPollInterval,
			),
		)
	}

	return result
}
