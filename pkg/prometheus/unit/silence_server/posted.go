package silence_server

import "slices"

func (s *Server) Posted() []string {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return slices.Clone(s.posted)
}
