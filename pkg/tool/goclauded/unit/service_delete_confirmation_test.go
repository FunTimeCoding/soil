package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"testing"
	"time"
)

func TestDeleteEmptySessionNeedsNoConfirmation(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("husk")
	r, e := s.Session.DeleteSession(t.Context(), "husk", "")
	assert.NoError(t, e)
	assert.String(t, "husk", r.Identifier)
	assert.Nil(t, s.Store.GetSession("husk"))
}

func TestDeleteRefusesWithoutConfirmation(t *testing.T) {
	s := service_tester.New(t)
	s.WriteSessionFile("doomed", "some-slug")
	assert.NoError(t, s.Transcript.PopulateCache(t.Context()))
	assert.NoError(t, s.Transcript.CheckConsistency(t.Context()))
	_, e := s.Session.DeleteSession(t.Context(), "doomed", "")
	assert.Error(t, e)
	assert.String(
		t,
		"session has a transcript, confirmation required",
		e.Error(),
	)
	assert.True(t, conflict.Is(e))
	assert.NotNil(t, s.Store.GetSession("doomed"))
}

func TestDeleteRejectsStaleConfirmation(t *testing.T) {
	s := service_tester.New(t)
	s.WriteSessionFile("doomed", "some-slug")
	assert.NoError(t, s.Transcript.PopulateCache(t.Context()))
	assert.NoError(t, s.Transcript.CheckConsistency(t.Context()))
	stale := s.Session.DeleteHash(t.Context(), "doomed")
	s.Store.EnsureSession("doomed")
	_, e := s.Session.DeleteSession(t.Context(), "doomed", stale)
	assert.Error(t, e)
	assert.String(t, "confirmation does not match this session", e.Error())
	assert.True(t, conflict.Is(e))
	assert.NotNil(t, s.Store.GetSession("doomed"))
}

func TestDeleteRejectsForeignConfirmation(t *testing.T) {
	s := service_tester.New(t)
	s.WriteSessionFile("doomed", "some-slug")
	s.WriteSessionFile("bystander", "other-slug")
	assert.NoError(t, s.Transcript.PopulateCache(t.Context()))
	assert.NoError(t, s.Transcript.CheckConsistency(t.Context()))
	_, e := s.Session.DeleteSession(
		t.Context(),
		"doomed",
		s.Session.DeleteHash(t.Context(), "bystander"),
	)
	assert.Error(t, e)
	assert.String(t, "confirmation does not match this session", e.Error())
	assert.True(t, conflict.Is(e))
	assert.NotNil(t, s.Store.GetSession("doomed"))
}

func TestDeletionResultCountsWhatWentAway(t *testing.T) {
	s := service_tester.New(t)
	r := s.Store.EnsureSession("rich")
	assert.NoError(
		t,
		s.Store.Store.LogEvent(
			t.Context(),
			"rich",
			constant.Announce,
			r.Callsign,
			map[string]string{constant.Topic: "counted"},
		),
	)
	_, e := s.Store.Store.UpsertCompletion(
		t.Context(),
		"rich",
		r.Callsign,
		constant.Complete,
		"counted",
		"summary body",
	)
	assert.NoError(t, e)
	assert.NoError(
		t,
		s.Store.Store.UpsertSummary(
			t.Context(),
			"rich",
			r.Callsign,
			"summary body",
		),
	)
	_, f := s.Store.Store.SetLabel(
		t.Context(),
		"rich",
		constant.FixtureLabelKey,
		[]string{"reviewer"},
	)
	assert.NoError(t, f)
	assert.NoError(
		t,
		s.Store.Store.SendPulse(t.Context(), "rich", r.Callsign, "a pulse", nil),
	)
	result, g := s.Session.DeleteSession(
		t.Context(),
		"rich",
		s.Session.DeleteHash(t.Context(), "rich"),
	)
	assert.NoError(t, g)
	assert.Integer(t, 1, result.Events)
	assert.Integer(t, 1, result.EventMetadata)
	assert.Integer(t, 1, result.Completions)
	assert.Integer(t, 1, result.Summaries)
	assert.Integer(t, 1, result.Labels)
	assert.Integer(t, 1, result.Pulses)
	assert.Nil(t, s.Store.GetSession("rich"))
}

func TestDeleteClearsCallsignQueueWindow(t *testing.T) {
	s := service_tester.New(t)
	r := s.Store.EnsureSession("husk")
	assert.NoError(
		t,
		s.Store.Store.PushQueue(
			t.Context(),
			"husk",
			r.Callsign,
			constant.QueueTimeout,
			"for husk",
		),
	)
	assert.NoError(
		t,
		s.Store.Store.SendNotification(
			t.Context(),
			"husk",
			r.Callsign,
			"Dale",
			"for husk",
			nil,
		),
	)
	s.Store.Advance(time.Minute)
	result, e := s.Session.DeleteSession(t.Context(), "husk", "")
	assert.NoError(t, e)
	assert.Integer(t, 1, result.Queue)
	assert.Integer(t, 1, result.Notifications)
}
