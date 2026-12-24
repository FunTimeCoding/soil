package runner

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/provision/constant"
)

func (r *Runner) holding(x context.Context, source string) bool {
	r.expirePause(x)
	p := r.Paused()

	if p == nil {
		return false
	}

	if r.runs != nil {
		record := r.runs.NewRun()
		record.TriggerSource = source
		record.Status = constant.StoreStatusPaused
		record.Output = fmt.Sprintf(constant.RunnerPausedFormat, p.Reason)
		record.GitHead = r.CurrentHead(x)
		r.capture(r.runs.Create(x, record))
	}

	r.logger.Structured(
		"apply_held",
		constant.RunnerSourceField,
		source,
		constant.RunnerPauseReasonField,
		p.Reason,
	)

	return true
}
