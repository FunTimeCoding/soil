package base

import (
	"github.com/funtimecoding/soil/pkg/time/clock_tester"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/metric_tester"
)

func WithClockedMetric() Option {
	return func(s *Server) {
		WithSkipGrafana()(s)
		WithMetric(
			metric_tester.WithInstances("alfa", "bravo"),
			metric_tester.WithClock(clock_tester.Window),
		)(s)
	}
}
