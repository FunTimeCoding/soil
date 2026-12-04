package identity_server

func WithoutNonce() Option {
	return func(s *Server) {
		s.withoutNonce = true
	}
}
