package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/time/window"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/event"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/mark"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/snapshot"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/unit/service_tester"
	"testing"
	"time"
)

func TestStoreRoundTrip(t *testing.T) {
	s := service_tester.New(t)
	now := time.Now()
	assert.NoError(
		t,
		s.Store.CreateEvent(
			t.Context(),
			event.Event{
				Time:      now,
				Process:   "ensembled",
				Subsystem: "com.apple.ensemble",
				Message:   "session started",
			},
		),
	)
	assert.NoError(
		t,
		s.Store.CreateEvent(
			t.Context(),
			event.Event{
				Time:    now.Add(-2 * time.Hour),
				Process: "rapportd",
				Message: "old event",
			},
		),
	)
	assert.NoError(
		t,
		s.Store.CreateSnapshot(
			t.Context(),
			snapshot.Snapshot{
				Time:  now,
				Kind:  "wireless",
				Key:   "awdl.Channel Sequence",
				Value: "{(44, 80MHz)}",
			},
		),
	)
	events, e := s.Service().Events(
		t.Context(),
		window.New(now.Add(-1*time.Hour), now.Add(time.Hour)),
		100,
	)
	assert.NoError(t, e)
	assert.Integer(t, 1, len(events))
	assert.String(t, "ensembled", events[0].Process)
	snapshots, f := s.Service().Snapshots(
		t.Context(),
		window.New(now.Add(-1*time.Hour), now.Add(time.Hour)),
		100,
	)
	assert.NoError(t, f)
	assert.Integer(t, 1, len(snapshots))
	assert.String(t, "wireless", snapshots[0].Kind)
	v, g := s.Service().Status(t.Context())
	assert.NoError(t, g)
	assert.NotNil(t, v.LastEvent)
}

func TestStoreMarks(t *testing.T) {
	s := service_tester.New(t)
	assert.NoError(
		t,
		s.Store.CreateMark(
			t.Context(),
			mark.New(time.Now().Add(-time.Minute), "broke", ""),
		),
	)
	_, f := s.Service().CreateMark(t.Context(), "recovered", "mouse cycled")
	assert.NoError(t, f)
	marks, g := s.Service().Marks(t.Context(), 10)
	assert.NoError(t, g)
	assert.Integer(t, 2, len(marks))
	assert.String(t, "recovered", marks[0].Label)
	v, h := s.Service().Status(t.Context())
	assert.NoError(t, h)
	assert.Integer(t, 2, v.Marks)
}
