package bidi_server

func (s *Server) Pause() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.gate = make(chan struct{})
}
