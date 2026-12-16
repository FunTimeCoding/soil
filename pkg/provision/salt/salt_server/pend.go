package salt_server

func (s *Server) Pend(minion string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.pending = append(s.pending, minion)
}
