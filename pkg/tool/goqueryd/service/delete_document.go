package service

import "context"

func (s *Service) DeleteDocument(
	x context.Context,
	collection string,
	path string,
) (bool, error) {
	return s.store.DeleteDocument(x, collection, path)
}
