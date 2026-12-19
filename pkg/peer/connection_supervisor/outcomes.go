package connection_supervisor

import "maps"

func (s *Supervisor) Outcomes() map[string]uint64 {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return maps.Clone(s.outcomes)
}
