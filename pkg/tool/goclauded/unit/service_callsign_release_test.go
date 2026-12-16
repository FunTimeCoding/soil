package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"sort"
	"testing"
	"time"
)

func TestCallsignReleasedAfterSevenDays(t *testing.T) {
	s := service_tester.New(t)
	r := s.RegisterActive("session-1")
	assert.True(t, r.Callsign != "")
	callsign := r.Callsign
	s.Store.Advance(8 * 24 * time.Hour)
	assert.Count(t, 0, s.Roster.RunTimeoutSweep(t.Context()))
	e := s.Store.GetSession("session-1")
	assert.Nil(t, e.Callsign)
	assert.String(t, callsign, e.Name)
}

func TestCallsignNotReleasedBeforeSevenDays(t *testing.T) {
	s := service_tester.New(t)
	r := s.RegisterActive("session-1")
	assert.True(t, r.Callsign != "")
	s.Store.Advance(6 * 24 * time.Hour)
	assert.Count(t, 0, s.Roster.RunTimeoutSweep(t.Context()))
	e := s.Store.GetSession("session-1")
	assert.NotNil(t, e.Callsign)
}

func TestCallsignRecycledAfterSweepRelease(t *testing.T) {
	s := service_tester.New(t)
	expected := []string{
		"Ash",
		"Blair",
		"Cedar",
		"Dale",
		"Ellis",
		"Frost",
		"Glen",
		"Harbor",
		"Jade",
		"Kent",
	}
	var callsigns []string

	for i := 0; ; i++ {
		r := s.RegisterActive(fmt.Sprintf("fill-%d", i))

		if r.Callsign == "" {
			break
		}

		callsigns = append(callsigns, r.Callsign)
	}

	sort.Strings(callsigns)
	assert.Integer(t, len(expected), len(callsigns))

	for i, v := range expected {
		assert.String(t, v, callsigns[i])
	}

	s.Store.Advance(8 * 24 * time.Hour)
	assert.Count(t, 0, s.Roster.RunTimeoutSweep(t.Context()))
	r := s.Register("after-sweep")
	assert.True(t, r.Callsign != "")
}
