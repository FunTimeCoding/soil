package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
	"time"
)

func TestCancelledTickLeavesImpressionQueued(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("tick-session")
	s.MemoryPeer.Failure = outage_tester.RefusedDial()
	s.Moment("tick-session", "kilo", "the light through the blinds")
	s.MemoryPeer.Failure = nil
	assert.NoError(t, s.MemoryGuard().Wait(t.Context()))
	x, cancel := context.WithCancel(t.Context())
	cancel()
	failures := s.Memory.DeliverImpressions(x)
	left, e := s.Store.Store.PendingImpressions(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 1, left)
	assert.Count(t, 0, s.MemoryPeer.Impressions)
	assert.Count(t, 1, failures)
	assert.ErrorIs(t, failures[0], context.Canceled)
}

func TestImpressionDeliveredAsTickEndsLeavesOutbox(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("tick-session")
	s.MemoryPeer.Failure = outage_tester.RefusedDial()
	s.Moment("tick-session", "kilo", "the light through the blinds")
	s.MemoryPeer.Failure = nil
	assert.NoError(t, s.MemoryGuard().Wait(t.Context()))
	x, cancel := context.WithCancel(t.Context())
	s.MemoryPeer.ImpressionHook = cancel
	assert.Count(t, 0, s.Memory.DeliverImpressions(x))
	left, e := s.Store.Store.PendingImpressions(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 0, left)
	assert.Count(t, 1, s.MemoryPeer.Impressions)
	assert.Count(t, 0, s.Reporter.Events())
}

func TestImpressionOfCancelledCallerStillLands(t *testing.T) {
	s := service_tester.New(t)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	s.Memory.ForwardImpression(
		x,
		"the light through the blinds",
		"kilo",
		time.Now(),
	)
	assert.Count(t, 1, s.MemoryPeer.Impressions)
	assert.Count(t, 0, s.Reporter.Events())
}
