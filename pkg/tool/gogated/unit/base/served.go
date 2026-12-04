package base

import "github.com/funtimecoding/soil/pkg/generative/model_context_server"

func (s *Server) Served() *model_context_server.Server {
	s.t.Helper()

	if s.served != nil {
		return s.served
	}

	d := s.Daemon()
	s.served = model_context_server.Mount(
		s.t,
		d,
		s.Reporter,
		model_context_server.WithListener(s.listener),
	)
	s.t.Cleanup(s.served.Close)

	return s.served
}
