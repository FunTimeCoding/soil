package seed_tracker

import "context"

func (s *Service) SetPosition(
	x context.Context,
	identifier uint,
	target int,
) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if e := s.store.SetPosition(x, identifier, target); e != nil {
		return e
	}

	s.notifier.NotifyDebounced()

	return nil
}
