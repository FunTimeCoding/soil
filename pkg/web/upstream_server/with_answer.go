package upstream_server

func WithAnswer(answers ...string) Option {
	return func(s *Server) {
		s.answers = answers
	}
}
