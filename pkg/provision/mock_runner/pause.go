package mock_runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/model/pause"
	"time"
)

func (r *Runner) Pause(
	_ context.Context,
	reason string,
	end *time.Time,
) (*pause.Pause, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if r.fail != nil {
		return nil, r.fail
	}

	r.pause = pause.Stub()
	r.pause.Start = time.Now()
	r.pause.Reason = reason
	r.pause.End = end
	copied := *r.pause

	return &copied, nil
}
