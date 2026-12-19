package apply_runner

func (r *Runner) Resume() error {
	return r.provision.Resume()
}
