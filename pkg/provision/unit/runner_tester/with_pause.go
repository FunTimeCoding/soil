package runner_tester

func WithPause(reason string) Option {
	return func(s *setup) {
		s.pause = reason
	}
}
