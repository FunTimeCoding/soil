package runner

import (
	"context"
	"time"
)

func (r *Runner) expirePause(x context.Context) {
	p := r.Paused()

	if p == nil || p.End == nil || time.Now().Before(*p.End) {
		return
	}

	if e := r.lift(x); e != nil {
		r.capture(e)

		return
	}

	r.logger.Structured("apply_pause_expired")
}
