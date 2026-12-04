package identity_server

func (s *Server) Discoveries() int {
	s.lock.Lock()
	defer s.lock.Unlock()

	return s.discoveries
}
