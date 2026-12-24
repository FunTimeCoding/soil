package roster

import "context"

func (s *Service) SessionCallsign(x context.Context, identifier string) (string, error) {
	return s.store.SessionCallsign(x, identifier)
}
