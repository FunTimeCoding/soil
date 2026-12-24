package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/delivery_tester"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"testing"
)

func TestChannelDrainLeavesDeferredEntries(t *testing.T) {
	s := service_tester.New(t)
	r1 := s.Check("session-1")
	r2 := s.Store.EnsureSession("session-2")
	s.Send(r2.Callsign, r1.Callsign, "deferred message")
	drained, e := s.Message.DrainImmediateQueue(
		t.Context(),
		"session-1",
		r1.Callsign,
	)
	assert.NoError(t, e)
	assert.Count(t, 0, drained)
	remaining := s.Check("session-1")
	assert.Count(
		t,
		1,
		delivery_tester.KindEntries(remaining.Entries, constant.QueueMessage),
	)
}

func TestChannelDrainTakesImmediateEntries(t *testing.T) {
	s := service_tester.New(t)
	r1 := s.Check("session-1")
	r2 := s.Store.EnsureSession("session-2")
	s.SendImmediate(r2.Callsign, r1.Callsign, "immediate message")
	drained, e := s.Message.DrainImmediateQueue(
		t.Context(),
		"session-1",
		r1.Callsign,
	)
	assert.NoError(t, e)
	assert.Count(t, 1, drained)
	assert.String(t, "message", drained[0].Kind)
	remaining := s.Check("session-1")
	assert.Count(
		t,
		0,
		delivery_tester.KindEntries(remaining.Entries, constant.QueueMessage),
	)
}

func TestBroadcastIsNeverImmediate(t *testing.T) {
	s := service_tester.New(t)
	r1 := s.Check("session-1")
	r2 := s.Store.EnsureSession("session-2")
	s.SendImmediate(r2.Callsign, "", "hotel")
	drained, e := s.Message.DrainImmediateQueue(
		t.Context(),
		"session-1",
		r1.Callsign,
	)
	assert.NoError(t, e)
	assert.Count(t, 0, drained)
	remaining := s.Check("session-1")
	assert.Count(
		t,
		1,
		delivery_tester.KindEntries(remaining.Entries, constant.QueueMessage),
	)
}

func TestRosterActivityIsNeverImmediate(t *testing.T) {
	s := service_tester.New(t)
	r1 := s.Check("session-1")
	r2 := s.Store.EnsureSession("session-2")
	s.Announce("session-2", r2.Callsign, "some work", "")
	drained, e := s.Message.DrainImmediateQueue(
		t.Context(),
		"session-1",
		r1.Callsign,
	)
	assert.NoError(t, e)
	assert.Count(t, 0, drained)
	remaining := s.Check("session-1")
	assert.Count(
		t,
		1,
		delivery_tester.KindEntries(
			remaining.Entries,
			constant.QueueSessionAnnounce,
		),
	)
}
