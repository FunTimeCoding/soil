package service

import "context"

func (s *Service) Unsubscribe(
	x context.Context,
	callsign string,
	root string,
) (bool, error) {
	if e := s.requireSubscriptions(); e != nil {
		return false, e
	}

	count, e := s.store.Delete(x, callsign, root)

	if e != nil {
		return false, e
	}

	if count == 0 {
		return false, nil
	}

	return true, s.forgetIfUnwatched(context.WithoutCancel(x), root)
}
