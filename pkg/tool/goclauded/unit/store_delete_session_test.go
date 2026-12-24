package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/store_tester"
	"testing"
)

func TestDeleteSession(t *testing.T) {
	s := store_tester.New(t)
	s.EnsureSession("session-1")
	assert.NotNil(t, s.GetSession("session-1"))
	assert.NoError(t, s.Store.DeleteSession(t.Context(), "session-1"))
	assert.Nil(t, s.GetSession("session-1"))
}

func TestDeleteSessionCascadesChildRecords(t *testing.T) {
	s := store_tester.New(t)
	r := s.EnsureSession("session-1")
	assert.NoError(
		t,
		s.Store.Announce(t.Context(), r.Callsign, "test topic", ""),
	)
	assert.NoError(
		t,
		s.Store.LogEvent(
			t.Context(),
			"session-1",
			constant.Announce,
			"Ash",
			map[string]string{constant.Topic: "test topic"},
		),
	)
	_, e := s.Store.UpsertCompletion(
		t.Context(),
		"session-1",
		"Ash",
		constant.Complete,
		"test topic",
		"test summary",
	)
	assert.NoError(t, e)
	assert.NoError(
		t,
		s.Store.UpsertSummary(
			t.Context(),
			"session-1",
			"Ash",
			"test summary body",
		),
	)
	_, f := s.Store.SetLabel(
		t.Context(),
		"session-1",
		constant.FixtureLabelKey,
		[]string{"reviewer"},
	)
	assert.NoError(t, f)
	assert.NoError(
		t,
		s.Store.SendPulse(t.Context(), "session-1", "Ash", "test pulse", nil),
	)
	completions := s.SessionCompletions("session-1")
	assert.Count(t, 1, completions)
	summary := s.SessionSummary("session-1")
	assert.True(t, summary != "")
	labels, g := s.Store.Labels(t.Context(), "session-1")
	assert.NoError(t, g)
	assert.Count(t, 1, labels)
	pulses, h := s.Store.SessionPulses(t.Context(), "session-1")
	assert.NoError(t, h)
	assert.Count(t, 1, pulses)
	eventCount, i := s.Store.CountEvents(t.Context())
	assert.NoError(t, i)
	assert.True(t, eventCount > 0)
	assert.NoError(t, s.Store.DeleteSession(t.Context(), "session-1"))
	assert.Nil(t, s.GetSession("session-1"))
	completions = s.SessionCompletions("session-1")
	assert.Count(t, 0, completions)
	summary = s.SessionSummary("session-1")
	assert.String(t, "", summary)
	labels, g = s.Store.Labels(t.Context(), "session-1")
	assert.NoError(t, g)
	assert.Count(t, 0, labels)
	pulses, h = s.Store.SessionPulses(t.Context(), "session-1")
	assert.NoError(t, h)
	assert.Count(t, 0, pulses)
	eventCount, i = s.Store.CountEvents(t.Context())
	assert.NoError(t, i)
	assert.Integer(t, 0, eventCount)
}
