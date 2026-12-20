package identity_server

func SkipNonce() Option {
	return func(s *Server) {
		s.withoutNonce = true
	}
}
