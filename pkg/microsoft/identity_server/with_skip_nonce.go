package identity_server

func WithSkipNonce() Option {
	return func(s *Server) {
		s.skipNonce = true
	}
}
