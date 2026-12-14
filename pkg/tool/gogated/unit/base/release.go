package base

import "github.com/funtimecoding/soil/pkg/errors"

func (s *Server) release() {
	if !s.served.Mounted() {
		errors.LogClose(s.listener)
	}
}
