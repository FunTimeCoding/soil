package cruise

import "context"

func (s *Service) releaseHeld(x context.Context, identifier string) (bool, error) {
	wakes, e := s.wakes(x, identifier)

	if e != nil || !wakes {
		return false, e
	}

	room, f := s.store.ImmediateRoom(x, identifier, "", s.clock())

	if f != nil || !room {
		return false, f
	}

	count, g := s.store.ReleaseHeldCruise(x, identifier)

	if g != nil || count == 0 {
		return false, g
	}

	return true, s.store.MarkWoken(x, identifier)
}
