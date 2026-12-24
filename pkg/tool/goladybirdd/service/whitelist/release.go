package whitelist

import "context"

func (s *Service) Release(x context.Context, raw string) error {
	d, e := domain(raw)

	if e != nil {
		return e
	}

	if f := s.store.Remove(x, d); f != nil {
		return f
	}

	s.notifier.NotifyDebounced()

	return nil
}
