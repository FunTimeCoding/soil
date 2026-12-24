package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/store_tester"
	"testing"
)

func TestQueueIsNotDeliveredToNextHolderOfName(t *testing.T) {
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
	inherited, e := s.Store.DrainQueue(t.Context(), "second", "Frost")
	assert.NoError(t, e)
	assert.Count(t, 0, inherited)
	own, f := s.Store.DrainQueue(t.Context(), "first", "Frost")
	assert.NoError(t, f)
	assert.Count(t, 1, own)
	assert.String(t, "for the first Frost", own[0].Body)
}

func TestNotificationIsNotDeliveredToNextHolderOfName(t *testing.T) {
	s := store_tester.New(t)
	s.AddSession("first", "Frost", nil, "2026-09-01 10:00:00+00:00")
	assert.NoError(
		t,
		s.Store.SendNotification(
			t.Context(),
			"first",
			"Frost",
			"Dale",
			"for the first",
			nil,
		),
	)
	s.AddSession("second", "Frost", "Frost", "2026-09-08 10:00:00+00:00")
	inherited, e := s.Store.PendingNotifications(t.Context(), "second")
	assert.NoError(t, e)
	assert.Count(t, 0, inherited)
	own, f := s.Store.PendingNotifications(t.Context(), "first")
	assert.NoError(t, f)
	assert.Count(t, 1, own)
}

func TestQueueStillCarriesCallsignForOlderReaders(t *testing.T) {
	s := store_tester.New(t)
	assert.NoError(
		t,
		s.Store.PushQueue(
			t.Context(),
			"holder",
			"Jade",
			constant.QueueMessage,
			"a body",
		),
	)
	var stored string
	assert.NoError(
		t,
		s.Store.Database(t.Context()).Raw(
			"SELECT callsign FROM queue WHERE body = ?",
			"a body",
		).Scan(&stored).Error,
	)
	assert.String(t, "Jade", stored)
}
