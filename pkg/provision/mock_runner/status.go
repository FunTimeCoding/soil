package mock_runner

import "github.com/funtimecoding/soil/pkg/provision/types/status"

func (r *Runner) Status() (*status.Status, error) {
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
