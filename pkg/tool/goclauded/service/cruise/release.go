package cruise

import "context"

func (s *Service) Release(x context.Context) []error {
	held, e := s.store.HeldCruiseSessions(x)

	if e != nil {
		return []error{e}
	}

	var result []error
	released := false

	for _, identifier := range held {
		promoted, f := s.releaseHeld(x, identifier)

		if f != nil {
			result = append(result, f)
		}

		released = released || promoted
	}

	if released {
		s.notifier.NotifyDebounced()
	}

	return result
}
