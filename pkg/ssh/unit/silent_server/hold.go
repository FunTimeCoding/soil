package silent_server

func (s *Server) hold() {
	for {
		c, e := s.listener.Accept()

		if e != nil {
			return
		}

		s.mutex.Lock()
		s.connections = append(s.connections, c)
		s.mutex.Unlock()
	}
}
