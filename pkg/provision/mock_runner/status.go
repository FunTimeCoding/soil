package mock_runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/types/status"
)

func (r *Runner) Status(x context.Context) (*status.Status, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if r.fail != nil {
		return nil, r.fail
	}

	result := status.New()

	if r.pause != nil {
		copied := *r.pause
		result.Pause = &copied
	}

	return result, nil
}
