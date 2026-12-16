package model_context_server

import "github.com/funtimecoding/soil/pkg/face"

func (s *Server) Close() {
	s.closed.Do(
		func() {
			s.pool.Close()

			if s.Lifecycle != nil {
				s.Lifecycle.Close()
			}

			if c, okay := s.mounted.(face.Closer); okay {
				c.Close()
			}

			if s.signer != nil {
				s.signer.Close()
			}
		},
	)
}
