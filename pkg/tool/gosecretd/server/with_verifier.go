package server

import "github.com/funtimecoding/soil/pkg/web/face"

func (s *Server) WithVerifier(v face.TokenVerifier) *Server {
	s.verifier = v

	return s
}
