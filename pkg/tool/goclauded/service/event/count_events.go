package event

import "context"

func (s *Service) CountEvents(x context.Context) (int64, error) {
	return s.store.CountEvents(x)
}
