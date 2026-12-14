package model_context_server

import "github.com/funtimecoding/soil/pkg/web/certificate_tester"

func WithSecure(c *certificate_tester.Certificate) Option {
	return func(s *Server) {
		s.certificate = c
	}
}
