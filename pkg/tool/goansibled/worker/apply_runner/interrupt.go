package apply_runner

func (r *Runner) Interrupt() {
	r.provision.Interrupt()
}
