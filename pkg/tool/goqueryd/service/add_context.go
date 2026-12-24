package service

import "context"

func (s *Service) AddContext(
	x context.Context,
	collection string,
	pathPrefix string,
	description string,
) error {
	return s.store.AddContext(x, collection, pathPrefix, description)
}
