package server

func (s *Server) stop() {
	s.stopped.Do(func() { close(s.stopping) })
}
