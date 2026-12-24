package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/store_tester"
	"testing"
)

func TestReleasePreservesSession(t *testing.T) {
	s := store_tester.New(t)
	r := s.EnsureSession("session-1")
	assert.NoError(t, s.Store.ReleaseCallsign(t.Context(), r.Callsign))
	e := s.GetSession("session-1")
	assert.FatalNotNil(t, e)
	assert.String(t, r.Callsign, e.Name)
	assert.Nil(t, e.Callsign)
}

func TestReleaseFreesCallsign(t *testing.T) {
	s := store_tester.New(t)
	var callsigns []string

	for i := 0; ; i++ {
		r := s.EnsureSession(fmt.Sprintf("fill-%d", i))

		if r.Callsign == "" {
			break
		}

		callsigns = append(callsigns, r.Callsign)
	}

	released := callsigns[0]
	assert.NoError(t, s.Store.ReleaseCallsign(t.Context(), released))
	r := s.EnsureSession("after-release")
	assert.String(t, released, r.Callsign)
}
