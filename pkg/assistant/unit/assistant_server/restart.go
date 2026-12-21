package assistant_server

func (s *Server) Restart() {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.socket == nil {
		return
	}

	closeNow(s.socket)
	s.socket = nil
}
