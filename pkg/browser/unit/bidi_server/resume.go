package bidi_server

func (s *Server) Resume() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.gate != nil {
		close(s.gate)
		s.gate = nil
	}
}
