package base

func (s *Server) Close() {
	s.served.Close()
}
