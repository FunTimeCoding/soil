package identity_server

func WithRefusedDiscovery() Option {
	return func(s *Server) {
		s.refusing = true
	}
}
