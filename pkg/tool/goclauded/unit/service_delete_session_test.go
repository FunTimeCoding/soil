package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"testing"
)

func TestDeleteSessionClearsTrackerState(t *testing.T) {
	s := service_tester.New(t)
	s.WriteSessionFile("doomed", "some-slug")
	assert.NoError(t, s.Transcript.PopulateCache(t.Context()))
	assert.NoError(t, s.Transcript.CheckConsistency(t.Context()))
	assert.NotNil(t, s.Store.GetSession("doomed"))
	_, e := s.Session.DeleteSession(
		t.Context(),
		"doomed",
		s.Session.DeleteHash(t.Context(), "doomed"),
	)
	errors.Panic(e)
	states, f := s.Store.Store.TrackerStates(t.Context())
	assert.NoError(t, f)
	_, tracked := states["doomed"]
	assert.False(t, tracked)
	assert.NoError(t, s.Transcript.PopulateCache(t.Context()))
	assert.NoError(t, s.Transcript.CheckConsistency(t.Context()))
	assert.Nil(t, s.Store.GetSession("doomed"))
}
