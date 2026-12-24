package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/context_load"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"testing"
)

func TestEmptyRefusalAcceptsHusk(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("husk")
	r := s.Store.GetSession("husk")
	result, e := s.Session.EmptyRefusal(t.Context(), r)
	assert.NoError(t, e)
	assert.Nil(t, result)
}

func TestEmptyRefusalNamesTurns(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("ghost")
	assert.NoError(
		t,
		s.Store.Store.UpdateFields(
			t.Context(),
			"ghost",
			map[string]any{"turn_count": 12},
		),
	)
	assert.String(t, "session has turns", s.SessionRefusal("ghost"))
}

func TestEmptyRefusalNamesTranscriptLines(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("ghost")
	assert.NoError(
		t,
		s.Store.Store.UpdateFields(
			t.Context(),
			"ghost",
			map[string]any{"lines": 400},
		),
	)
	assert.String(t, "session has transcript lines", s.SessionRefusal("ghost"))
}

func TestEmptyRefusalNamesCompletions(t *testing.T) {
	s := service_tester.New(t)
	r := s.Store.EnsureSession("held")
	_, e := s.Store.Store.UpsertCompletion(
		t.Context(),
		"held",
		r.Callsign,
		constant.Complete,
		"a topic",
		"a summary",
	)
	assert.NoError(t, e)
	assert.String(t, "session has completions", s.SessionRefusal("held"))
}

func TestEmptyRefusalNamesSummary(t *testing.T) {
	s := service_tester.New(t)
	r := s.Store.EnsureSession("held")
	assert.NoError(
		t,
		s.Store.Store.UpsertSummary(
			t.Context(),
			"held",
			r.Callsign,
			"a summary",
		),
	)
	assert.String(t, "session has a summary", s.SessionRefusal("held"))
}

func TestEmptyRefusalNamesLabels(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("held")
	_, e := s.Store.Store.SetLabel(
		t.Context(),
		"held",
		constant.FixtureLabelKey,
		[]string{"reviewer"},
	)
	assert.NoError(t, e)
	assert.String(t, "session has labels", s.SessionRefusal("held"))
}

func TestEmptyRefusalNamesPulses(t *testing.T) {
	s := service_tester.New(t)
	r := s.Store.EnsureSession("held")
	assert.NoError(
		t,
		s.Store.Store.SendPulse(t.Context(), "held", r.Callsign, "a pulse", nil),
	)
	assert.String(t, "session has pulses", s.SessionRefusal("held"))
}

func TestEmptyRefusalNamesContextLoads(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("held")
	load := context_load.Stub()
	load.SessionIdentifier = "held"
	load.CallIdentifier = "call-1"
	load.Reference = "memory-1"
	load.Kind = "memory"
	assert.NoError(
		t,
		s.Store.Store.SaveContextLoads(t.Context(), []context_load.Load{*load}),
	)
	assert.String(t, "session has context loads", s.SessionRefusal("held"))
}

func TestEmptyRefusalNamesEventsBeyondLifecycle(t *testing.T) {
	s := service_tester.New(t)
	r := s.Store.EnsureSession("held")
	assert.NoError(
		t,
		s.Store.Store.LogEvent(
			t.Context(),
			"held",
			constant.Announce,
			r.Callsign,
			map[string]string{constant.Topic: "a topic"},
		),
	)
	assert.String(
		t,
		"session has events beyond its lifecycle",
		s.SessionRefusal("held"),
	)
}

func TestEmptyRefusalIgnoresLifecycleEvents(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("husk")
	assert.NoError(t, s.Roster.CloseSession(t.Context(), "husk", "logout"))
	r := s.Store.GetSession("husk")
	result, e := s.Session.EmptyRefusal(t.Context(), r)
	assert.NoError(t, e)
	assert.Nil(t, result)
}
