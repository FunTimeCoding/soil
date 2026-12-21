package base

import "github.com/funtimecoding/soil/pkg/operation_clock"

func (s *Server) Tick() {
	s.t.Helper()

	for _, w := range s.daemon.Workers() {
		if c, okay := w.(*operation_clock.Clock); okay {
			c.Poll(s.t.Context())
		}
	}
}
