package model_context

import "github.com/funtimecoding/soil/pkg/errors"

func (s *Server) Close() {
	errors.PanicClose(s.server)
}
