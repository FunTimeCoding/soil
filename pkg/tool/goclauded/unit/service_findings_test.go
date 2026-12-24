package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"testing"
	"time"
)

func TestFindingsCleanState(t *testing.T) {
	s := service_tester.New(t)
	s.WriteSessionFile("healthy", "some-slug")
	assert.NoError(t, s.Transcript.PopulateCache(t.Context()))
	assert.NoError(t, s.Transcript.CheckConsistency(t.Context()))
	result, e := s.Roster.Findings(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 0, result)
}

func TestFindingsPoolExhausted(t *testing.T) {
	s := service_tester.New(t)
	assert.Count(t, 0, s.KindFindings(constant.PoolExhausted))

	for i := 0; ; i++ {
		r := s.Register(fmt.Sprintf("fill-%d", i))

		if r.Callsign == "" {
			break
		}
	}

	result := s.KindFindings(constant.PoolExhausted)
	assert.Count(t, 1, result)
	assert.String(t, "", result[0].Subject)
}

func TestFindingsIgnoreLiveSessionAwaitingSweep(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("running")
	assert.Count(t, 0, s.KindFindings(constant.MissingTranscriptEmpty))
	assert.Count(t, 0, s.KindFindings(constant.MissingTranscriptKept))
	s.Store.Advance(31 * time.Minute)
	assert.Count(t, 1, s.KindFindings(constant.MissingTranscriptEmpty))
}

func TestFindingsMissingTranscriptSplit(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("husk")
	s.Store.EnsureSession("named")
	assert.NoError(
		t,
		s.Store.Store.UpdateFields(
			t.Context(),
			"named",
			map[string]any{"alias": "kept-by-hand"},
		),
	)
	s.Store.Advance(31 * time.Minute)
	empty := s.KindFindings(constant.MissingTranscriptEmpty)
	assert.Count(t, 1, empty)
	assert.String(t, "husk", empty[0].Subject)
	kept := s.KindFindings(constant.MissingTranscriptKept)
	assert.Count(t, 1, kept)
	assert.String(t, "named", kept[0].Subject)
	assert.String(t, "session has an alias", kept[0].Detail)
}

func TestFindingsOrphanTrackerState(t *testing.T) {
	s := service_tester.New(t)
	s.WriteSessionFile("vanished", "some-slug")
	assert.NoError(t, s.Transcript.PopulateCache(t.Context()))
	assert.NoError(t, s.Transcript.CheckConsistency(t.Context()))
	assert.Count(t, 0, s.KindFindings(constant.OrphanTrackerState))
	assert.NoError(t, s.Store.Store.DeleteSession(t.Context(), "vanished"))
	result := s.KindFindings(constant.OrphanTrackerState)
	assert.Count(t, 1, result)
	assert.String(t, "vanished", result[0].Subject)
}

func TestFindingsUnownedQueue(t *testing.T) {
	s := service_tester.New(t)
	assert.NoError(
		t,
		s.Store.Store.PushQueue(
			t.Context(),
			"",
			"Nobody",
			constant.QueueTimeout,
			"orphaned",
		),
	)
	result := s.KindFindings(constant.UnownedQueue)
	assert.Count(t, 1, result)
	assert.String(t, "", result[0].Subject)
	assert.Integer(t, 1, result[0].Count)
	assert.StringContains(t, "Nobody", result[0].Detail)
}

func TestFindingsUnownedNotification(t *testing.T) {
	s := service_tester.New(t)
	assert.NoError(
		t,
		s.Store.Store.SendNotification(
			t.Context(),
			"",
			"Nobody",
			"Dale",
			"orphaned",
			nil,
		),
	)
	result := s.KindFindings(constant.UnownedNotification)
	assert.Count(t, 1, result)
	assert.String(t, "", result[0].Subject)
	assert.StringContains(t, "Nobody", result[0].Detail)
}

func TestFindingsStaleCallsign(t *testing.T) {
	s := service_tester.New(t)
	r := s.RegisterActive("lingering")
	assert.Count(t, 0, s.KindFindings(constant.StaleCallsign))
	s.Store.Advance(8 * 24 * time.Hour)
	result := s.KindFindings(constant.StaleCallsign)
	assert.Count(t, 1, result)
	assert.String(t, r.Callsign, result[0].Subject)
}

func TestFindingsStaleCallsignClearedBySweep(t *testing.T) {
	s := service_tester.New(t)
	s.RegisterActive("lingering")
	s.Store.Advance(8 * 24 * time.Hour)
	assert.Count(t, 1, s.KindFindings(constant.StaleCallsign))
	assert.Count(t, 0, s.Roster.RunTimeoutSweep(t.Context()))
	assert.Count(t, 0, s.KindFindings(constant.StaleCallsign))
}
