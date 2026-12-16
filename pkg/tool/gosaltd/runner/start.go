package runner

func (r *Runner) Start() {
	r.provision.Start()
	r.keyClock.Start()
}
