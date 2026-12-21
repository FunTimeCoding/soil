package runner

func (r *Runner) Close() {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if r.closed {
		return
	}

	r.closed = true
	close(r.stop)
	r.scope.Cancel()

	if !r.started {
		r.drainChannels()
		close(r.finished)
	}
}
