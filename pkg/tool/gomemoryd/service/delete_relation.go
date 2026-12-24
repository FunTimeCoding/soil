package service

import "context"

func (s *Service) DeleteRelation(
	x context.Context,
	sourceIdentifier int64,
	targetIdentifier int64,
) (bool, error) {
	return s.store.DeleteRelation(x, sourceIdentifier, targetIdentifier)
}
