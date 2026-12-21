package topic_runner

func (r *Runner) Close() {
	r.clock.Close()
}
