package openbao_server

func (s *Server) Deleted() []string {
	s.lock.Lock()
	defer s.lock.Unlock()

	return s.deleted
}
