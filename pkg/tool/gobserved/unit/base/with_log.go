package base

import "github.com/funtimecoding/soil/pkg/tool/gobserved/unit/log_tester"

func WithLog() Option {
	return func(s *Server) {
		s.Log = log_tester.New(s.t)
	}
}
