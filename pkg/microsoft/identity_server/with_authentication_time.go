package identity_server

import "time"

func WithAuthenticationTime(age time.Duration) Option {
	return func(s *Server) {
		s.authenticated = new(age)
	}
}
