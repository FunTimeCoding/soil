package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/event_query"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/delivery_tester"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"testing"
	"time"
)

func TestInactivitySweepSkipsActiveLog(t *testing.T) {
	s := service_tester.New(t)
	r := s.Register("session-1")
	assert.True(t, r.Callsign != "")
	s.Update("session-1", r.Callsign, "working", "", "")
	s.Store.Advance(2 * time.Hour)
	assert.NoError(
		t,
		s.Store.Store.UpdateFields(
			t.Context(),
			"session-1",
			map[string]any{"last_activity_time": s.Store.Clock()()},
		),
	)
	assert.Count(t, 0, s.Roster.RunTimeoutSweep(t.Context()))
	e := s.Store.GetSession("session-1")
	assert.String(t, "", e.TimeoutKind)
}

func TestInactivitySweepFiresOnStaleLog(t *testing.T) {
	s := service_tester.New(t)
	r := s.Register("session-1")
	assert.True(t, r.Callsign != "")
	s.Update("session-1", r.Callsign, "working", "", "")
	assert.NoError(
		t,
		s.Store.Store.UpdateFields(
			t.Context(),
			"session-1",
			map[string]any{"last_activity_time": s.Store.Clock()()},
		),
	)
	s.Store.Advance(2 * time.Hour)
	assert.Count(t, 0, s.Roster.RunTimeoutSweep(t.Context()))
	e := s.Store.GetSession("session-1")
	assert.True(t, e.TimeoutKind != "")
}

func TestHalfHourQuietIsNoTimeout(t *testing.T) {
	s := service_tester.New(t)
	r := s.Check("session-1")
	s.Announce("session-1", r.Callsign, "still working", "")
	s.Check("session-1")
	s.Store.Advance(30 * time.Minute)
	assert.Count(t, 0, s.Roster.RunTimeoutSweep(t.Context()))
	r = s.Check("session-1")
	assert.Count(
		t,
		0,
		delivery_tester.KindEntries(r.Entries, constant.QueueTimeout),
	)
}

func TestTimeoutIsDeliveredOnce(t *testing.T) {
	s := service_tester.New(t)
	r := s.Check("session-1")
	s.Announce("session-1", r.Callsign, "working", "")
	s.Check("session-1")
	s.Store.Advance(2 * time.Hour)
	assert.Count(t, 0, s.Roster.RunTimeoutSweep(t.Context()))
	first := s.Check("session-1")
	assert.Count(
		t,
		1,
		delivery_tester.KindEntries(first.Entries, constant.QueueTimeout),
	)
	second := s.Check("session-1")
	assert.Count(
		t,
		0,
		delivery_tester.KindEntries(second.Entries, constant.QueueTimeout),
	)
}

func TestTimeoutIsLoggedForOthers(t *testing.T) {
	s := service_tester.New(t)
	r := s.Check("session-1")
	s.Announce("session-1", r.Callsign, "going quiet", "")
	s.Store.Advance(2 * time.Hour)
	assert.Count(t, 0, s.Roster.RunTimeoutSweep(t.Context()))
	events := s.Store.Events(
		event_query.New().Kind(constant.InactivityTimeout).SetLimit(10),
	)
	assert.Count(t, 1, events)
	assert.String(t, r.Callsign, events[0].Actor)
}
