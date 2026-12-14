package base

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/web/option"
)

func (s *Server) Served() *model_context_server.Server {
	s.t.Helper()

	if s.served != nil {
		return s.served
	}

	s.served = model_context_server.New(s.t, option.New(""))
	s.served.Mount(s.Daemon())

	return s.served
}
