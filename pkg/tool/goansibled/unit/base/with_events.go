package base

import "github.com/funtimecoding/soil/pkg/tool/goansibled/unit/service_tester"

func WithEvents(stream string) Option {
	return func(s *Server) {
		service_tester.WithEvents(stream)(s.Tester)
	}
}
