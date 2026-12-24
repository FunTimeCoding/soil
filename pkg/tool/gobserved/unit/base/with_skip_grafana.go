package base

func WithSkipGrafana() Option {
	return func(s *Server) {
		s.skipGrafana = true
	}
}
