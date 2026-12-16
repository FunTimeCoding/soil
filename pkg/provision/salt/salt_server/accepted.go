package salt_server

import "slices"

func (s *Server) Accepted() []string {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return slices.Clone(s.accepted)
}
