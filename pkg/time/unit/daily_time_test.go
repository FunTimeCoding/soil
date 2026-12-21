package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/time/daily_time"
	"testing"
	"time"
	_ "time/tzdata"
)

func TestDailyTimeLaterTodayIsToday(t *testing.T) {
	now := time.Date(2026, time.May, 4, 7, 30, 0, 0, time.UTC)
	assert.Any(
		t,
		time.Date(2026, time.May, 4, 9, 0, 0, 0, time.UTC),
		daily_time.New(9, 0, time.UTC).Next(now),
	)
}

func TestDailyTimeAlreadyPastIsTomorrow(t *testing.T) {
	now := time.Date(2026, time.May, 4, 9, 0, 0, 0, time.UTC)
	assert.Any(
		t,
		time.Date(2026, time.May, 5, 9, 0, 0, 0, time.UTC),
		daily_time.New(9, 0, time.UTC).Next(now),
	)
}

func TestDailyTimeKeepsWallClockAcrossDaylightSaving(t *testing.T) {
	chicago, e := time.LoadLocation("America/Chicago")
	assert.NoError(t, e)
	now := time.Date(2026, time.March, 7, 10, 0, 0, 0, chicago)
	next := daily_time.New(9, 0, chicago).Next(now)
	assert.String(t, "2026-03-08T09:00:00-05:00", next.Format(time.RFC3339))
	assert.Any(t, 22*time.Hour, next.Sub(now))
}

func TestDailyTimeReadsNowInItsOwnLocation(t *testing.T) {
	chicago, e := time.LoadLocation("America/Chicago")
	assert.NoError(t, e)
	now := time.Date(2026, time.May, 5, 3, 30, 0, 0, time.UTC)
	assert.String(
		t,
		"2026-05-04T23:00:00-05:00",
		daily_time.New(23, 0, chicago).Next(now).Format(time.RFC3339),
	)
}
