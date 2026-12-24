package document

import "maps"

func (s *Service) DocumentCounts() map[string]int {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return maps.Clone(s.counts)
}
