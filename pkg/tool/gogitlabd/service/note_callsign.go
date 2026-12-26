package service

import "context"

func (s *Service) noteCallsign(
	x context.Context,
	instance string,
	identifier int64,
) (string, error) {
	n, e := s.store.SessionNote(x, instance, identifier)

	if e != nil || n == nil {
		return "", e
	}

	return n.Callsign, nil
}
