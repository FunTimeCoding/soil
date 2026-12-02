package page_server

func (s *Server) Cursors() []string {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return append([]string{}, s.cursors...)
}
