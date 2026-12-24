package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/time/window"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/store_tester"
	"testing"
	"time"
)

func TestDeleteQueueWindow(t *testing.T) {
	s := store_tester.New(t)
	assert.NoError(
		t,
		s.Store.PushQueue(
			t.Context(),
			"held",
			"Frost",
			constant.QueueTimeout,
			"first",
		),
	)
	assert.NoError(
		t,
		s.Store.PushQueue(
			t.Context(),
			"held",
			"Frost",
			constant.QueueSessionAnnounce,
			"second",
		),
	)
	assert.NoError(
		t,
		s.Store.PushQueue(
			t.Context(),
			constant.FixtureOtherSession,
			"Nora",
			constant.QueueTimeout,
			"other holder",
		),
	)
	before := time.Now().Add(-time.Hour)
	early, e := s.Store.DeleteQueueWindow(
		t.Context(),
		"Frost",
		window.New(before, before.Add(time.Minute)),
	)
	assert.NoError(t, e)
	assert.Integer(t, 0, early)
	since := window.Whole().WithStart(before)
	removed, f := s.Store.DeleteQueueWindow(t.Context(), "Frost", since)
	assert.NoError(t, f)
	assert.Integer(t, 2, removed)
	survivor, g := s.Store.DeleteQueueWindow(t.Context(), "Nora", since)
	assert.NoError(t, g)
	assert.Integer(t, 1, survivor)
}

func TestDeleteNotificationWindow(t *testing.T) {
	s := store_tester.New(t)
	assert.NoError(
		t,
		s.Store.SendNotification(
			t.Context(),
			"held",
			"Frost",
			"Dale",
			"settled",
			nil,
		),
	)
	assert.NoError(
		t,
		s.Store.SendNotification(
			t.Context(),
			constant.FixtureOtherSession,
			"Nora",
			"Dale",
			"other holder",
			nil,
		),
	)
	before := time.Now().Add(-time.Hour)
	early, e := s.Store.DeleteNotificationWindow(
		t.Context(),
		"Frost",
		window.New(before, before.Add(time.Minute)),
	)
	assert.NoError(t, e)
	assert.Integer(t, 0, early)
	since := window.Whole().WithStart(before)
	removed, f := s.Store.DeleteNotificationWindow(t.Context(), "Frost", since)
	assert.NoError(t, f)
	assert.Integer(t, 1, removed)
	survivor, g := s.Store.DeleteNotificationWindow(t.Context(), "Nora", since)
	assert.NoError(t, g)
	assert.Integer(t, 1, survivor)
}
