package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/delivery_tester"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"testing"
	"time"
)

func TestAnnounceClearsPendingTimeout(t *testing.T) {
	s := service_tester.New(t)
	r := s.Check("session-1")
	s.Announce("session-1", r.Callsign, "working", "")
	s.Check("session-1")
	s.Store.Advance(2 * time.Hour)
	assert.Count(t, 0, s.Roster.RunTimeoutSweep(t.Context()))
	s.Announce("session-1", r.Callsign, "back again", "")
	r = s.Check("session-1")
	timeouts := delivery_tester.KindEntries(r.Entries, constant.QueueTimeout)
	assert.Count(t, 0, timeouts)
}
