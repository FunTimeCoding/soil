package dependency_source

import "context"

func (s *Source) Reachable(x context.Context) error {
	return s.client.Reachable(x)
}
