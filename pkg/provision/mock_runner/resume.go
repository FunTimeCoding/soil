package mock_runner

import "context"

func (r *Runner) Resume(_ context.Context) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if r.fail != nil {
		return r.fail
	}

	r.pause = nil

	return nil
}
