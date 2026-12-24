package decision_queue

import "context"

func (s *Service) Clear(
	x context.Context,
	identifier uint,
	line string,
	heard string,
) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if e := s.store.ClearDecision(x, identifier, line, heard); e != nil {
		return e
	}

	s.notifier.NotifyDebounced()

	return nil
}
