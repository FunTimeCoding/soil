package roster

import "context"

func (s *Service) StampTurnEnd(x context.Context, sessionIdentifier string) error {
	return s.store.StampTurnEnd(x, sessionIdentifier, s.clock())
}
