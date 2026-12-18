package mock_runner

import (
	"github.com/funtimecoding/soil/pkg/provision/model/pause"
	"time"
)

func (r *Runner) Pause(
	reason string,
	end *time.Time,
) (*pause.Pause, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if r.fail != nil {
		return nil, r.fail
	}

	r.pause = pause.Stub()
	r.pause.CreatedAt = time.Now()
	r.pause.Reason = reason
	r.pause.End = end
	copied := *r.pause

	return &copied, nil
}
