package runner

func (r *Runner) Resume() error {
	if e := r.lift(); e != nil {
		return e
	}

	r.logger.Structured("apply_resumed")

	select {
	case r.resumed <- struct{}{}:
	default:
	}

	return nil
}
