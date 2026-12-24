package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/store_tester"
	"testing"
)

func TestUnkeyedRowStillReachesItsCallsignHolder(t *testing.T) {
	s := store_tester.New(t)
	s.AddSession("holder", "Jade", "Jade", "2026-09-01 10:00:00+00:00")
	s.AddQueueRow(
		"Jade",
		"written before the backfill",
		"2026-09-02 10:00:00+00:00",
	)
	drained, e := s.Store.DrainQueue(t.Context(), "holder", "Jade")
	assert.NoError(t, e)
	assert.Count(t, 1, drained)
	assert.String(t, "written before the backfill", drained[0].Body)
}

func TestUnkeyedRowIsNotReachedWithoutCallsign(t *testing.T) {
	s := store_tester.New(t)
	s.AddSession("holder", "Jade", nil, "2026-09-01 10:00:00+00:00")
	s.AddQueueRow(
		"Jade",
		"written before the backfill",
		"2026-09-02 10:00:00+00:00",
	)
	drained, e := s.Store.DrainQueue(t.Context(), "holder", "")
	assert.NoError(t, e)
	assert.Count(t, 0, drained)
}

func TestKeyedRowIsNeverReachedByFallback(t *testing.T) {
	s := store_tester.New(t)
	s.AddSession("first", "Frost", nil, "2026-09-01 10:00:00+00:00")
	assert.NoError(
		t,
		s.Store.PushQueue(
			t.Context(),
			"first",
			"Frost",
			constant.QueueMessage,
			"for the first Frost",
		),
	)
	s.AddSession("second", "Frost", "Frost", "2026-09-08 10:00:00+00:00")
	drained, e := s.Store.DrainQueue(t.Context(), "second", "Frost")
	assert.NoError(t, e)
	assert.Count(t, 0, drained)
}

func TestUnkeyedPendingEntryIsRetractedByCallsign(t *testing.T) {
	s := store_tester.New(t)
	s.AddSession("holder", "Jade", "Jade", "2026-09-01 10:00:00+00:00")
	s.AddQueueRow("Jade", "a stale prompt", "2026-09-02 10:00:00+00:00")
	assert.NoError(
		t,
		s.Store.DeletePendingQueue(
			t.Context(),
			"holder",
			"Jade",
			constant.QueueMessage,
		),
	)
	drained, e := s.Store.DrainQueue(t.Context(), "holder", "Jade")
	assert.NoError(t, e)
	assert.Count(t, 0, drained)
}
