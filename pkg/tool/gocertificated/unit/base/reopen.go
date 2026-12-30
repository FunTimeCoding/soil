package base

func (s *Server) Reopen(path string) *Server {
	s.option.LitePath = path

	return s
}
