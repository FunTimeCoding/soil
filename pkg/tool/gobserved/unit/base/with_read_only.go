package base

func WithReadOnly() Option {
	return func(s *Server) {
		s.ReadOnly()
	}
}
