package upstream_server

func (s *Server) Body(i int) string {
	s.t.Helper()
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if i >= len(s.bodies) {
		s.t.Fatalf("request %d never reached %s", i, s.URL)
	}

	return s.bodies[i]
}
