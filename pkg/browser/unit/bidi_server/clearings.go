package bidi_server

func (s *Server) Clearings() int {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return s.clearings
}
