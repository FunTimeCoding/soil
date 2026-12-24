package apply_runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	provisionConstant "github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/tool/goterraformd/constant"
	"time"
)

func (r *Runner) apply(
	x context.Context,
	parameters map[string]any,
	triggerSource string,
) any {
	r.clearOrphanedLock(x)
	r.pending = nil
	record := r.store.NewRun()
	record.TriggerSource = triggerSource
	record.Status = provisionConstant.StoreStatusRunning
	record.GitHead = r.provision.CurrentHead(x)

	if f := r.store.Create(x, record); f != nil {
		if classify.Reportable(f) {
			r.reporter.CaptureException(f)
		}

		return nil
	}

	r.logger.Structured("terraform_apply_start")
	target, _ := parameters[constant.Target].(string)
	record.Scope = target
	start := time.Now()
	e := r.planApply(x, record, target)
	record.DurationMillisecond = time.Since(start).Milliseconds()

	if e != nil {
		record.Status = provisionConstant.StoreStatusError
		r.logger.Structured("terraform_apply_error", "error", e.Error())
	} else {
		record.Status = provisionConstant.StoreStatusSuccess
		r.logger.Structured("terraform_apply_done")
	}

	r.metrics.RunsTotal.WithLabelValues(record.Status).Inc()
	r.metrics.ApplyDuration.Observe(time.Since(start).Seconds())

	if g := r.store.Update(context.WithoutCancel(x), record); g != nil &&
		classify.Reportable(g) {
		r.reporter.CaptureException(g)
	}

	return record
}
