package apply_runner

func (r *Runner) Close() {
	r.provision.Close()
	r.keyClock.Close()
}
