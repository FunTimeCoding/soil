package model_context_server

func WithAuthentication() Option {
	return func(s *Server) {
		s.authentication = true
	}
}
