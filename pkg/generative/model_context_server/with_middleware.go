package model_context_server

import "net/http"

func WithMiddleware(middleware ...func(http.Handler) http.Handler) Option {
	return func(s *Server) {
		s.middleware = middleware
	}
}
