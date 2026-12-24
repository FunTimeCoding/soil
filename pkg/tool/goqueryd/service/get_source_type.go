package service

import "context"

func (s *Service) GetSourceType(
	x context.Context,
	collection string,
	pathPrefix string,
) (string, error) {
	return s.store.GetSourceType(x, collection, pathPrefix)
}
