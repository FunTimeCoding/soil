package service

import "time"

func (s *Service) WithClock(clock func() time.Time) *Service {
	s.clock = clock

	return s
}
