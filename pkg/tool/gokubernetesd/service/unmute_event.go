package service

import "context"

func (s *Service) UnmuteEvent(x context.Context, identifier uint) error {
	return s.store.DeleteMuteRule(x, identifier)
}
