package seed_tracker

import "context"

func (s *Service) Reorder(x context.Context, identifiers []uint) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if e := s.store.Reorder(x, identifiers); e != nil {
		return e
	}

	s.notifier.NotifyDebounced()

	return nil
}
