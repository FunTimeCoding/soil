package runner

import (
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/model/pause"
	"strings"
	"time"
)

func (r *Runner) Pause(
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
		return nil, validation.New(constant.RunnerPausePast)
	}

	if end != nil && end.Sub(now) > constant.RunnerPauseLongest {
		return nil, validation.New(
			constant.RunnerPauseTooLong,
			constant.RunnerPauseLongest,
		)
	}

	p := pause.Stub()
	p.CreatedAt = now
	p.Reason = reason
	p.End = end

	if e := r.pauses.Set(p); e != nil {
		return nil, e
	}

	r.pauseMutex.Lock()
	r.paused = p
	r.pauseMutex.Unlock()
	r.logger.Structured("apply_paused", constant.RunnerPauseReasonField, reason)

	return r.Paused(), nil
}
