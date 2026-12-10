package base

import "github.com/funtimecoding/soil/pkg/tool/gobserved/unit/alert_tester"

func WithAlert(o ...alert_tester.Option) Option {
	return func(s *Server) {
		s.Alert = alert_tester.New(
			s.t,
			append(
				[]alert_tester.Option{alert_tester.WithReporter(s.Reporter)},
				o...)...,
		)
	}
}
