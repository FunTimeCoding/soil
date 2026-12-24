package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"testing"
)

func TestRedactedLoadsHideNameAndReference(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("redacted-session")
	s.MemoryPeer.Redacted = map[int64]bool{109: true}
	s.WriteContextLoadFile("redacted-session")
	s.Transcript.EnrichSession(t.Context(), "redacted-session")
	loads, e := s.Transcript.SessionContextLoads(
		t.Context(),
		"redacted-session",
	)
	assert.NoError(t, e)
	seen := false

	for _, entry := range loads {
		if entry.Name == "kilo" {
			seen = true
		}

		assert.True(t, entry.Reference != "109")
	}

	assert.True(t, !seen)
}

func TestUnredactedLoadsKeepTheirNames(t *testing.T) {
	s := service_tester.New(t)
	s.Store.EnsureSession("plain-session")
	s.WriteContextLoadFile("plain-session")
	s.Transcript.EnrichSession(t.Context(), "plain-session")
	loads, e := s.Transcript.SessionContextLoads(t.Context(), "plain-session")
	assert.NoError(t, e)
	seen := false

	for _, entry := range loads {
		if entry.Name == "kilo" {
			seen = true
		}
	}

	assert.True(t, seen)
}
