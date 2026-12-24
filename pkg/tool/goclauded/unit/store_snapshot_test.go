package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/store_tester"
	"testing"
	"time"
)

func TestSnapshotTablesIsolated(t *testing.T) {
	s := store_tester.New(t)
	assert.NoError(
		t,
		s.Store.SaveRateSnapshot(t.Context(), 26, 20, time.Now(), time.Now()),
	)
	assert.NoError(
		t,
		s.Store.SaveFableSnapshot(t.Context(), 34, "Wed 8:59 PM", nil),
	)
	rate, e := s.Store.LatestRateSnapshot(t.Context())
	assert.NoError(t, e)
	assert.FatalNotNil(t, rate)
	assert.Integer(t, 26, rate.FiveHourPercent)
	assert.Integer(t, 20, rate.SevenDayPercent)
	fable, f := s.Store.LatestFableSnapshot(t.Context())
	assert.NoError(t, f)
	assert.FatalNotNil(t, fable)
	assert.Integer(t, 34, fable.Percent)
	assert.String(t, "Wed 8:59 PM", fable.Reset)
}

func TestFableSnapshotResetAt(t *testing.T) {
	s := store_tester.New(t)
	at := time.Date(2026, 9, 15, 14, 59, 59, 0, time.UTC)
	assert.NoError(t, s.Store.SaveFableSnapshot(t.Context(), 34, "", &at))
	fable, e := s.Store.LatestFableSnapshot(t.Context())
	assert.NoError(t, e)
	assert.FatalNotNil(t, fable)
	assert.FatalNotNil(t, fable.ResetTime)
	assert.String(t, "", fable.Reset)
	assert.True(t, at.Equal(*fable.ResetTime))
}

func TestLatestRateSurvivesFableWrite(t *testing.T) {
	s := store_tester.New(t)
	assert.NoError(
		t,
		s.Store.SaveRateSnapshot(t.Context(), 26, 20, time.Now(), time.Now()),
	)
	assert.NoError(
		t,
		s.Store.SaveFableSnapshot(t.Context(), 34, "Wed 8:59 PM", nil),
	)
	assert.NoError(
		t,
		s.Store.SaveFableSnapshot(t.Context(), 35, "Wed 8:59 PM", nil),
	)
	rate, e := s.Store.LatestRateSnapshot(t.Context())
	assert.NoError(t, e)
	assert.FatalNotNil(t, rate)
	assert.Integer(t, 26, rate.FiveHourPercent)
}
