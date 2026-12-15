package overview

import "time"

func (s *Service) LastRead() time.Time {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return s.lastRead
}
