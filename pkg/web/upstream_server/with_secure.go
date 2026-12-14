package upstream_server

func WithSecure() Option {
	return func(s *Server) {
		s.secure = true
	}
}
