package base

import "github.com/funtimecoding/soil/pkg/tool/gotelemetryd/service/issue"

func (s *Server) Issue() *issue.Service {
	s.t.Helper()

	return issue.New(s.Store(), s.clock)
}
