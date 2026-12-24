package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"testing"
	"time"
)

func TestSweepRemovesClosedEmptySessionAtOnce(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("husk")
	assert.NoError(
		t,
		s.Roster.CloseSession(t.Context(), "husk", "prompt_input_exit"),
	)
	assert.Count(t, 0, s.Roster.RunTimeoutSweep(t.Context()))
	assert.Nil(t, s.Store.GetSession("husk"))
}

func TestSweepKeepsUnmarkedEmptySessionUntilCutoff(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("husk")
	assert.Count(t, 0, s.Roster.RunTimeoutSweep(t.Context()))
	assert.NotNil(t, s.Store.GetSession("husk"))
	s.Store.Advance(25 * time.Hour)
	assert.Count(t, 0, s.Roster.RunTimeoutSweep(t.Context()))
	assert.Nil(t, s.Store.GetSession("husk"))
}

func TestSweepKeepsClosedSessionWithContent(t *testing.T) {
	s := service_tester.New(t)
	s.WriteSessionFile("spoken", "some-slug")
	assert.NoError(t, s.Transcript.PopulateCache(t.Context()))
	assert.NoError(t, s.Transcript.CheckConsistency(t.Context()))
	assert.NoError(t, s.Roster.CloseSession(t.Context(), "spoken", "logout"))
	s.Store.Advance(25 * time.Hour)
	assert.Count(t, 0, s.Roster.RunTimeoutSweep(t.Context()))
	assert.NotNil(t, s.Store.GetSession("spoken"))
}

func TestSweepKeepsMetadataGhost(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("ghost")
	assert.NoError(
		t,
		s.Store.Store.UpdateFields(
			t.Context(),
			"ghost",
			map[string]any{"alias": "named-by-hand"},
		),
	)
	s.Store.Advance(25 * time.Hour)
	assert.Count(t, 0, s.Roster.RunTimeoutSweep(t.Context()))
	assert.NotNil(t, s.Store.GetSession("ghost"))
}

func TestSweepKeepsDescribedSession(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("described")
	assert.NoError(
		t,
		s.Store.Store.UpdateFields(
			t.Context(),
			"described",
			map[string]any{"description": "written by hand"},
		),
	)
	s.Store.Advance(25 * time.Hour)
	assert.Count(t, 0, s.Roster.RunTimeoutSweep(t.Context()))
	assert.NotNil(t, s.Store.GetSession("described"))
}

func TestSweptSessionReregistersOnResume(t *testing.T) {
	s := service_tester.New(t)
	first := s.Store.EnsureSession("husk")
	assert.NoError(t, s.Roster.CloseSession(t.Context(), "husk", "logout"))
	assert.Count(t, 0, s.Roster.RunTimeoutSweep(t.Context()))
	assert.Nil(t, s.Store.GetSession("husk"))
	second := s.Store.EnsureSession("husk")
	r := s.Store.GetSession("husk")
	assert.FatalNotNil(t, r)
	assert.Nil(t, r.CloseTime)
	assert.Integer(t, 0, r.TurnCount)
	assert.True(t, first.Callsign != "")
	assert.True(t, second.Callsign != "")
}
