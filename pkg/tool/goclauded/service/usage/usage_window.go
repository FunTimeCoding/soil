package usage

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/usage_window"
)

func (s *Service) UsageWindow(x context.Context) *usage_window.Window {
	latest, e := s.store.LatestRateSnapshot(x)

	if e != nil || latest == nil {
		return nil
	}

	end := latest.SevenDayReset
	start := end.AddDate(0, 0, -7)
	rate, f := s.store.RateSnapshots(x, start)

	if f != nil {
		return nil
	}

	fable, g := s.store.FableSnapshots(x, start)

	if g != nil {
		return nil
	}

	return usage_window.New(start, end, s.clock(), rate, fable)
}
