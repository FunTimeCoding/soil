package bidi_server

func (s *Server) Window() string {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return s.window
}
