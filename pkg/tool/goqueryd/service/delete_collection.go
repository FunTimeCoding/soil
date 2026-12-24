package service

import "context"

func (s *Service) DeleteCollection(x context.Context, name string) (bool, error) {
	return s.store.DeleteCollection(x, name)
}
