package service

import "context"

func (s *Service) RemoveContext(
	x context.Context,
	collection string,
	pathPrefix string,
) (bool, error) {
	return s.store.RemoveContext(x, collection, pathPrefix)
}
