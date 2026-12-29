package link_board

import "maps"

func (s *Service) Values() map[string][]string {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	result := make(map[string][]string, len(s.values))
	maps.Copy(result, s.values)

	return result
}
