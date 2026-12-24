package roster

import "context"

func (s *Service) ResolveCallsign(x context.Context, c string) (string, error) {
	return s.store.ResolveCallsign(x, c)
}
