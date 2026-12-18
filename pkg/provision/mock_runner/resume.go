package mock_runner

func (r *Runner) Resume() error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if r.fail != nil {
		return r.fail
	}

	r.pause = nil

	return nil
}
