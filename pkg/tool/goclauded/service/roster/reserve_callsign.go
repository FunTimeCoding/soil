package roster

import "context"

func (s *Service) ReserveCallsign(x context.Context, resumed string) (string, error) {
	if resumed != "" {
		return s.store.RestoreCallsign(x, resumed)
	}

	return s.store.ReserveCallsign(x)
}
