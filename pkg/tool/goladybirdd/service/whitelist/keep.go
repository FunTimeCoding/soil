package whitelist

import "context"

func (s *Service) Keep(x context.Context, raw string) error {
	d, e := domain(raw)

	if e != nil {
		return e
	}

	if f := s.store.Add(x, d); f != nil {
		return f
	}

	s.notifier.NotifyDebounced()

	return nil
}
