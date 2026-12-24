package cruise

import "context"

func (s *Service) Set(
	x context.Context,
	sessionIdentifier string,
	text string,
) error {
	grace, e := ParseGrace(text)

	if e != nil {
		return e
	}

	if f := s.store.SetCruise(x, sessionIdentifier, grace); f != nil {
		return f
	}

	s.notifier.NotifyDebounced()

	return nil
}
