package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"testing"
	"time"
)

func TestAwaitCallsignHoldsUntilSessionTakesPrompt(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("session-1")
	assert.String(
		t,
		"",
		s.AwaitCallsign(t.Context(), "session-1", s.Store.Clock()(), 0),
	)
}

func TestAwaitCallsignReturnsOnPromptAfterChannelStarted(t *testing.T) {
	s := service_tester.New(t)
	since := s.Store.Clock()().Add(-time.Second)
	r := s.Check("session-1")
	assert.String(
		t,
		r.Callsign,
		s.AwaitCallsign(t.Context(), "session-1", since, 0),
	)
}

func TestAwaitCallsignIgnoresPromptOlderThanChannel(t *testing.T) {
	s := service_tester.New(t)
	s.Check("session-1")
	s.Store.Advance(time.Minute)
	assert.String(
		t,
		"",
		s.AwaitCallsign(t.Context(), "session-1", s.Store.Clock()(), 0),
	)
}

func TestAwaitCallsignNeedsNoAnnounce(t *testing.T) {
	s := service_tester.New(t)
	since := s.Store.Clock()().Add(-time.Second)
	r := s.Check("session-1")
	assert.String(t, "", s.Store.GetSession("session-1").Topic)
	assert.String(
		t,
		r.Callsign,
		s.AwaitCallsign(t.Context(), "session-1", since, 0),
	)
}

func TestAwaitCallsignWakesOnNextPrompt(t *testing.T) {
	s := service_tester.New(t)
	r := s.Check("session-1")
	s.Store.Advance(time.Minute)
	since := s.Store.Clock()()
	result := make(chan string, 1)
	go func() {
		result <- s.AwaitCallsign(
			t.Context(),
			"session-1",
			since,
			constant.ChannelHold,
		)
	}()

	select {
	case <-result:
		t.Fatal("callsign returned before the next prompt")
	case <-time.After(50 * time.Millisecond):
	}

	s.Store.Advance(time.Minute)
	s.Check("session-1")

	select {
	case callsign := <-result:
		assert.String(t, r.Callsign, callsign)
	case <-time.After(time.Second):
		t.Fatal("await did not wake on the prompt")
	}
}

func TestAwaitCallsignReleasesWhenCallerGoesAway(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("session-1")
	x, cancel := context.WithCancel(t.Context())
	result := make(chan string, 1)
	go func() {
		result <- s.AwaitCallsign(
			x,
			"session-1",
			s.Store.Clock()(),
			constant.ChannelHold,
		)
	}()
	s.AwaitSubscribers(1)
	cancel()

	select {
	case callsign := <-result:
		assert.String(t, "", callsign)
	case <-time.After(time.Second):
		t.Fatal("await did not release on cancellation")
	}
}

func TestAwaitCallsignReleasesWhenServiceStops(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("session-1")
	result := make(chan string, 1)
	go func() {
		result <- s.AwaitCallsign(
			t.Context(),
			"session-1",
			s.Store.Clock()(),
			constant.ChannelHold,
		)
	}()
	s.AwaitSubscribers(1)
	s.Close()

	select {
	case callsign := <-result:
		assert.String(t, "", callsign)
	case <-time.After(time.Second):
		t.Fatal("await did not release when the service stopped")
	}
}
