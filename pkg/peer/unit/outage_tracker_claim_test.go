package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/peer/outage_tracker"
	"github.com/funtimecoding/soil/pkg/time/clock_tester"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
	"time"
)

func TestClaimedTrackerLeavesLastingOutageToItsRegistry(t *testing.T) {
	c := clock_tester.New(timeConstant.ClockTesterStart)
	m := memory.New()
	r := outage_tracker.New(m).WithClock(c.Now)
	r.Claim()
	assert.NotNil(t, r.Observe("sentry", outage_tester.RefusedDial()))
	c.Advance(time.Hour)
	r.Observe("sentry", outage_tester.RefusedDial())
	assert.Count(t, 0, m.Events())
}
