package service

import "context"

func (s *Service) WirelessAvailable(x context.Context) bool {
	_, e := s.wireless.Readings(x)

	return e == nil
}
