package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/argument"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
)

func TestRedactionFailsClosedWhileMemoryIsDown(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("closed-session")
	s.WriteContextLoadFile("closed-session")
	s.Transcript.EnrichSession(t.Context(), "closed-session")
	s.MemoryPeer.Failure = outage_tester.RefusedDial()
	loads, e := s.Transcript.SessionContextLoads(t.Context(), "closed-session")
	assert.Count(t, 0, loads)
	assert.True(t, unavailable.Is(e))
	assert.StringContains(t, "memory unreachable since", e.Error())
	assert.StringContains(t, "loads hidden", e.Error())
}

func TestContextPanelSaysWhenMemoryIsDown(t *testing.T) {
	s := service_tester.New(t).Panel("panel-session")
	s.MemoryPeer.Failure = outage_tester.RefusedDial()
	assert.StringContains(
		t,
		"memory unreachable since",
		s.Memory.ContextPanel(t.Context(), "panel-session"),
	)
}

func TestTimelineSaysWhenMemoryIsDown(t *testing.T) {
	s := service_tester.New(t)
	s.MemoryPeer.Failure = outage_tester.RefusedDial()
	entries, e := s.Event.Timeline(t.Context(), argument.Timeline{Limit: 10})
	assert.NoError(t, e)
	assert.Count(t, 1, entries)
	assert.String(t, "memory_unreachable", entries[0].Kind)
}

func TestMomentWhileMemoryIsDownIsDeliveredLaterWithItsTime(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("moment-session")
	s.MemoryPeer.Failure = outage_tester.RefusedDial()
	s.Moment("moment-session", "kilo", "the light through the blinds")
	assert.Count(t, 0, s.MemoryPeer.Impressions)
	pending, e := s.Store.Store.PendingImpressions(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 1, pending)
	s.MemoryPeer.Failure = nil
	assert.NoError(t, s.MemoryGuard().Wait(t.Context()))
	assert.Count(t, 0, s.Memory.DeliverImpressions(t.Context()))
	assert.Count(t, 1, s.MemoryPeer.Impressions)
	assert.String(
		t,
		"the light through the blinds",
		s.MemoryPeer.Impressions[0].Content,
	)
	assert.True(
		t,
		s.MemoryPeer.Impressions[0].CaptureTime.Equal(pending[0].CaptureTime),
	)
	left, f := s.Store.Store.PendingImpressions(t.Context())
	assert.NoError(t, f)
	assert.Count(t, 0, left)
	assert.Count(t, 0, s.Reporter.Events())
}

func TestRefusedImpressionGoesToSentryAndLeavesOutbox(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("refused-session")
	s.MemoryPeer.Failure = outage_tester.RefusedDial()
	s.Moment("refused-session", "lima", "first")
	s.Moment("refused-session", "lima", "second")
	s.MemoryPeer.Failure = nil
	assert.NoError(t, s.MemoryGuard().Wait(t.Context()))
	s.MemoryPeer.Failure = errors.New("save impression status: 400: too long")
	assert.Count(t, 0, s.Memory.DeliverImpressions(t.Context()))
	left, e := s.Store.Store.PendingImpressions(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 0, left)
	reported := s.Reporter.Events()
	assert.Count(t, 2, reported)
	assert.MapValue(
		t,
		"second",
		reported[1].Context,
		constant.ImpressionContent,
	)
}
