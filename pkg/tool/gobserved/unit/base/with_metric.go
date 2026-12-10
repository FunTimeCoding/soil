package base

import "github.com/funtimecoding/soil/pkg/tool/gobserved/unit/metric_tester"

func WithMetric(o ...metric_tester.Option) Option {
	return func(s *Server) {
		s.Metric = metric_tester.New(
			s.t,
			append(
				[]metric_tester.Option{metric_tester.WithReporter(s.Reporter)},
				o...)...,
		)
	}
}
