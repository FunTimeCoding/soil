package service

import "context"

func (s *Service) SetSourceType(
	x context.Context,
	collection string,
	pathPrefix string,
	sourceType string,
) error {
	return s.store.SetSourceType(x, collection, pathPrefix, sourceType)
}
