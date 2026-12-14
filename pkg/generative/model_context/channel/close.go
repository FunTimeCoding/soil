package channel

import "github.com/funtimecoding/soil/pkg/errors"

func (s *Server) Close() {
	errors.PanicClose(s.server)
}
