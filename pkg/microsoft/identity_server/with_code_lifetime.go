package identity_server

import "time"

func WithCodeLifetime(d time.Duration) Option {
	return func(s *Server) {
		s.codeLifetime = d
	}
}
