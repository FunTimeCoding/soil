package agent_runner

func (r *Runner) Finished() <-chan struct{} {
	return r.finished
}
