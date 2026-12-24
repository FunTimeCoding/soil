package usage

import (
	"context"
	"time"
)

func (s *Service) RecordFable(
	x context.Context,
	percent int,
	reset string,
	resetTime *time.Time,
) error {
	latest, e := s.store.LatestFableSnapshot(x)

	if e != nil {
		return e
	}

	if latest != nil && latest.Percent == percent && latest.Reset == reset {
		return nil
	}

	if f := s.store.SaveFableSnapshot(x, percent, reset, resetTime); f != nil {
		return f
	}

	return s.store.TrimFableSnapshots(x)
}
