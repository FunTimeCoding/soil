package service

import "context"

func (s *Service) Delete(x context.Context, identifier uint) error {
	if e := s.store.Delete(x, identifier); e != nil {
		return e
	}

	s.notifier.NotifyDebounced()

	return nil
}
