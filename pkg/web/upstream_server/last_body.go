package upstream_server

func (s *Server) LastBody() string {
	s.t.Helper()

	return s.Body(s.Count() - 1)
}
