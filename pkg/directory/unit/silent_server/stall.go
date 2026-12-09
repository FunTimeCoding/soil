package silent_server

import "github.com/funtimecoding/soil/pkg/errors"

func (s *Server) Stall(accepted func()) {
	go func() {
		c, e := s.listener.Accept()

		if e != nil {
			return
		}

		defer errors.LogClose(c)
		accepted()
		<-s.t.Context().Done()
	}()
}
