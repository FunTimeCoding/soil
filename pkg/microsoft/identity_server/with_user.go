package identity_server

func WithUser(u User) Option {
	return func(s *Server) {
		s.User = u
	}
}
