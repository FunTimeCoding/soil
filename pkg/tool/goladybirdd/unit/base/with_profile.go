package base

func WithProfile(path string) Option {
	return func(s *Server) {
		s.profile = path
	}
}
