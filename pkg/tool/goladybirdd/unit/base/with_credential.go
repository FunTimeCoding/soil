package base

func WithCredential() Option {
	return func(s *Server) {
		s.credential = true
	}
}
