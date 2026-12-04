package relying_server

import "github.com/funtimecoding/soil/pkg/errors"

func (s *Server) release() {
	if s.served == nil {
		errors.LogClose(s.listener)
	}
}
