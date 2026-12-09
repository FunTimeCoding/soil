package service

import "time"

func (s *Service) Now() time.Time {
	return s.clock()
}
