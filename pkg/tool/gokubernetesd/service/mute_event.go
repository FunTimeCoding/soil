package service

import "context"

func (s *Service) MuteEvent(
	x context.Context,
	reason string,
	message string,
	cluster string,
) error {
	return s.store.CreateMuteRule(x, reason, message, cluster)
}
