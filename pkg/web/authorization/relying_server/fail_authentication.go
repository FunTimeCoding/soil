package relying_server

func (s *Server) FailAuthentication(e error) {
	s.lock.Lock()
	defer s.lock.Unlock()
	s.failure = e
}
