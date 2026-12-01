package digest_server

func (s *Server) Challenges() int {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return s.challenges
}
