package runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/model/pause"
	"strings"
	"time"
)

func (r *Runner) Pause(
	x context.Context,
	reason string,
	end *time.Time,
) (*pause.Pause, error) {
	if r.pauses == nil {
		return nil, unavailable.Format(constant.RunnerPauseUnsupported)
	}

	if strings.TrimSpace(reason) == "" {
		return nil, validation.New(constant.RunnerPauseReason)
	}

	now := time.Now()

	if end != nil && !end.After(now) {
		return nil, validation.New(constant.RunnerPauseExpired)
	}

	if end != nil && end.Sub(now) > constant.RunnerPauseLongest {
		return nil, validation.New(
			constant.RunnerPauseTooLong,
			constant.RunnerPauseLongest,
		)
	}

	p := pause.Stub()
	p.Start = now
	p.Reason = reason
	p.End = end
	stored, e := r.pauses.Set(x, p)

	if e != nil {
		return nil, e
	}

	r.pauseMutex.Lock()
	r.paused = stored
	r.pauseMutex.Unlock()
	r.logger.Structured("apply_paused", constant.RunnerPauseReasonField, reason)

	return r.Paused(), nil
}
