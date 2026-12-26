package base

func (s *Server) Shutdown() {
	s.ContextServer.Close()
}
