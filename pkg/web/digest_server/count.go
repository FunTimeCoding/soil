package digest_server

func (s *Server) Count() int {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return s.requests
}
