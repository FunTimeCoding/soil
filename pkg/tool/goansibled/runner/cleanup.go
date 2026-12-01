package runner

func (r *Runner) cleanup() {
	r.store.Cleanup()
	r.events.Cleanup()
}
