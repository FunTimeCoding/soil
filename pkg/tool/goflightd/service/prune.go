package service

import "context"

func (s *Service) Prune(x context.Context) []error {
	cutoff := s.clock().Add(-s.retention)
	events, e := s.store.PruneEvents(x, cutoff)

	if e != nil {
		return []error{e}
	}

	snapshots, f := s.store.PruneSnapshots(x, cutoff)

	if f != nil {
		return []error{f}
	}

	if events > 0 || snapshots > 0 {
		s.logger.Structured("pruned", "events", events, "snapshots", snapshots)
	}

	return nil
}
