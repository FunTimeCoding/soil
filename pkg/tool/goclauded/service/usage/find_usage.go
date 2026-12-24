package usage

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/usage_result"
	"time"
)

func (s *Service) FindUsage(x context.Context) (*usage_result.Result, bool, error) {
	rate, e := s.store.LatestRateSnapshot(x)

	if e != nil || rate == nil {
		return nil, false, e
	}

	fable, f := s.store.LatestFableSnapshot(x)

	if f != nil {
		return nil, false, f
	}

	fablePercent := 0
	fableReset := ""
	var fableResetTime time.Time
	updated := rate.CreateTime
	windowStart := rate.SevenDayReset.Add(-constant.SevenDayWindow)

	if fable != nil && fable.CreateTime.After(windowStart) {
		fablePercent = fable.Percent
		fableReset = fable.Reset

		if fable.ResetTime != nil {
			fableResetTime = *fable.ResetTime
		}

		if fable.CreateTime.After(updated) {
			updated = fable.CreateTime
		}
	}

	return usage_result.New(
		rate.FiveHourPercent,
		rate.FiveHourReset,
		rate.SevenDayPercent,
		rate.SevenDayReset,
		fablePercent,
		fableReset,
		fableResetTime,
		updated,
	), true, nil
}
