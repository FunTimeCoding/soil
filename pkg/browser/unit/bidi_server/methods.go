package bidi_server

func (s *Server) Methods() []string {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	result := make([]string, 0, len(s.received))

	for _, r := range s.received {
		result = append(result, r.Method)
	}

	return result
}
