package service

import "context"

func (s *Service) IsMuted(
	x context.Context,
	reason string,
	message string,
	cluster string,
) (bool, error) {
	return s.store.IsMuted(x, reason, message, cluster)
}
