package runner

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors/sentry/recovery"
	"github.com/funtimecoding/soil/pkg/provision/constant"
)

func (r *Runner) syncTick(x context.Context) bool {
	changed := false
	v := recovery.Catch(func() { changed = r.gitSync(x) })

	if v == nil {
		if r.syncFailures > 0 {
			r.logger.Structured(
				"git_sync_recovered",
				constant.RunnerConsecutive,
				r.syncFailures,
			)
			r.syncFailures = 0
		}

		return changed
	}

	if x.Err() != nil {
		return false
	}

	r.syncFailures++
	e, okay := v.(error)

	if !okay {
		e = fmt.Errorf("%v", v)
	}

	if r.syncFailures == 1 {
		r.reporter.CaptureException(e)
	} else {
		r.logger.Structured(
			"git_sync_failed",
			constant.RunnerError,
			e.Error(),
			constant.RunnerStderr,
			stderr(e),
			constant.RunnerConsecutive,
			r.syncFailures,
		)
	}

	r.recovery.RunContext(x, func() { r.healRepository(x) })

	return false
}
