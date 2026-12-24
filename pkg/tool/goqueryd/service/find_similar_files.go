package service

import "context"

func (s *Service) FindSimilarFiles(
	x context.Context,
	path string,
	limit int,
) ([]string, error) {
	return s.store.FindSimilarFiles(x, path, limit)
}
