package decision_queue

import "context"

func (s *Service) Bump(x context.Context, identifier uint) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if e := s.store.BumpDecision(x, identifier); e != nil {
		return e
	}

	s.notifier.NotifyDebounced()

	return nil
}
