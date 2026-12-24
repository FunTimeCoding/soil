package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/time_tick"
	"testing"
	"time"
)

func TestTicksHoursWithinTwoDays(t *testing.T) {
	start := time.Date(2026, 12, 14, 10, 30, 0, 0, time.UTC)
	ticks := time_tick.Ticks(start, start.Add(24*time.Hour))
	assert.True(t, len(ticks) > 0 && len(ticks) <= 8)
	assert.String(t, "12:00", ticks[0].Label)
}

func TestTicksWeekdaysWithinWeek(t *testing.T) {
	start := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	ticks := time_tick.Ticks(start, start.AddDate(0, 0, 5))
	assert.Count(t, 5, ticks)
	assert.String(t, "Tue", ticks[0].Label)
}

func TestTicksDatesThinnedOverMonth(t *testing.T) {
	end := time.Date(2026, 12, 14, 18, 0, 0, 0, time.UTC)
	ticks := time_tick.Ticks(end.AddDate(0, 0, -30), end)
	assert.True(t, len(ticks) >= 4 && len(ticks) <= 8)

	for _, v := range ticks {
		assert.Integer(t, 0, v.Time.YearDay()%5)
	}

	assert.String(t, "Nov 16", ticks[0].Label)
}
