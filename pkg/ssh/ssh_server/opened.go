package ssh_server

func (s *Server) Opened() int {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return len(s.connections)
}
