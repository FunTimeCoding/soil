package apply_runner

func (r *Runner) cleanup() {
	r.store.Cleanup()
	r.events.Cleanup()
}
