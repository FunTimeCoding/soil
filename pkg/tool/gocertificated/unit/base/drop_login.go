package base

import "github.com/funtimecoding/soil/pkg/generative/model_context_server"

func (s *Server) DropLogin() *Server {
	s.option.Authorization = nil
	s.served = model_context_server.New(s.t, &s.option.Web)

	return s
}
