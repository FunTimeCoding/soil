package bidi_server

func (s *Server) MissingWindow(handle string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.missing = handle
}
