package server

import "net/http"

func (s *Server) WithMiddleware(
	middleware ...func(http.Handler) http.Handler,
) *Server {
	s.middleware = append(s.middleware, middleware...)

	return s
}
