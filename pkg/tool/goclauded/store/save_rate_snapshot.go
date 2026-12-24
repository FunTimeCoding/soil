package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/rate_snapshot"
	"time"
)

func (s *Store) SaveRateSnapshot(
	x context.Context,
	fiveHourPercent int,
	sevenDayPercent int,
	fiveHourReset time.Time,
	sevenDayReset time.Time,
) error {
	return s.database.WithContext(x).Create(
		rate_snapshot.New(
			fiveHourPercent,
			sevenDayPercent,
			fiveHourReset,
			sevenDayReset,
			s.clock(),
		),
	).Error
}
