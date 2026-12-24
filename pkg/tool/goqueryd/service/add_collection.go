package service

import "context"

func (s *Service) AddCollection(
	x context.Context,
	name string,
	path string,
	pattern string,
) error {
	return s.store.AddCollection(x, name, path, pattern)
}
