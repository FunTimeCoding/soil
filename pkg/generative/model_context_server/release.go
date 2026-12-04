package model_context_server

import "github.com/funtimecoding/soil/pkg/errors"

func (s *Server) release() {
	if s.Lifecycle == nil {
		errors.LogClose(s.listener)
	}
}
