package base

func WithoutGrafana() Option {
	return func(s *Server) {
		s.withoutGrafana = true
	}
}
