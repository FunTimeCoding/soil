package discord_server

import "slices"

func (s *Server) Afters() []string {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return slices.Clone(s.afters)
}
