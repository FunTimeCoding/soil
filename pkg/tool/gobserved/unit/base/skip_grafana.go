package base

func SkipGrafana() Option {
	return func(s *Server) {
		s.withoutGrafana = true
	}
}
