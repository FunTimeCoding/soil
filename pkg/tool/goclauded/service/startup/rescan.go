package startup

import "context"

func (s *Service) Rescan(x context.Context) []error {
	return append(s.Prepare(x), s.search.Backfill(x)...)
}
