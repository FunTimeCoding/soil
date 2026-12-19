package usage

import "time"

func (s *Service) RecordFable(
	percent int,
	reset string,
	resetTime *time.Time,
) error {
	latest, e := s.store.LatestFableSnapshot()

	if e != nil {
		return e
	}

	if latest != nil && latest.Percent == percent && latest.Reset == reset {
		return nil
	}

	s.store.SaveFableSnapshot(percent, reset, resetTime)
	s.store.TrimFableSnapshots()

	return nil
}
