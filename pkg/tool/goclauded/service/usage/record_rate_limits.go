package usage

import (
	"context"
	"time"
)

func (s *Service) RecordRateLimits(
	x context.Context,
	fiveHourPercent int,
	sevenDayPercent int,
	fiveHourReset time.Time,
	sevenDayReset time.Time,
) error {
	latest, e := s.store.LatestRateSnapshot(x)

	if e != nil {
		return e
	}

	if latest != nil &&
		latest.FiveHourPercent == fiveHourPercent &&
		latest.SevenDayPercent == sevenDayPercent {
		return nil
	}

	if f := s.store.SaveRateSnapshot(
		x,
		fiveHourPercent,
		sevenDayPercent,
		fiveHourReset,
		sevenDayReset,
	); f != nil {
		return f
	}

	return s.store.TrimRateSnapshots(x)
}
