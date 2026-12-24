package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"testing"
	"time"
)

func TestAwaitImmediateQueueReturnsEntriesAlreadyWaiting(t *testing.T) {
	s := service_tester.New(t)
	r1 := s.Check("session-1")
	r2 := s.Store.EnsureSession("session-2")
	s.SendImmediate(r2.Callsign, r1.Callsign, "immediate message")
	drained := s.AwaitImmediateQueue(t.Context(), "session-1", r1.Callsign, 0)
	assert.Count(t, 1, drained)
	assert.String(t, "message", drained[0].Kind)
}

func TestAwaitImmediateQueueReturnsNothingWhenQueueIsEmpty(t *testing.T) {
	s := service_tester.New(t)
	r1 := s.Check("session-1")
	assert.Count(
		t,
		0,
		s.AwaitImmediateQueue(t.Context(), "session-1", r1.Callsign, 0),
	)
}

func TestAwaitImmediateQueueWakesWhenEntryArrivesDuringWait(t *testing.T) {
	s := service_tester.New(t)
	r1 := s.Check("session-1")
	r2 := s.Store.EnsureSession("session-2")
	result := make(chan []queue.Entry, 1)
	go func() {
		result <- s.AwaitImmediateQueue(
			t.Context(),
			"session-1",
			r1.Callsign,
			constant.ChannelHold,
		)
	}()
	s.AwaitSubscribers(1)
	s.SendImmediate(r2.Callsign, r1.Callsign, "immediate message")

	select {
	case drained := <-result:
		assert.Count(t, 1, drained)
		assert.String(t, "message", drained[0].Kind)
	case <-time.After(time.Second):
		t.Fatal("await did not wake on the immediate entry")
	}
}

func TestAwaitImmediateQueueReleasesWhenServiceStops(t *testing.T) {
	s := service_tester.New(t)
	r1 := s.Check("session-1")
	result := make(chan []queue.Entry, 1)
	go func() {
		result <- s.AwaitImmediateQueue(
			t.Context(),
			"session-1",
			r1.Callsign,
			constant.ChannelHold,
		)
	}()
	s.AwaitSubscribers(1)
	s.Stop()

	select {
	case drained := <-result:
		assert.Count(t, 0, drained)
	case <-time.After(time.Second):
		t.Fatal("await did not release when the service stopped")
	}

	assert.String(t, r1.Callsign, s.Check("session-1").Callsign)
}
