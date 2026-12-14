package base

import "github.com/funtimecoding/soil/pkg/generative/model_context_server"

func (s *Server) Served() *model_context_server.Server {
	s.t.Helper()

	if !s.served.Mounted() {
		s.served.Mount(s.Daemon())
	}

	return s.served
}
