package runner

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"time"
)

func (r *Runner) expirePause() {
	p := r.Paused()

	if p == nil || p.End == nil || time.Now().Before(*p.End) {
		return
	}

	errors.PanicOnError(r.lift())
	r.logger.Structured("apply_pause_expired")
}
