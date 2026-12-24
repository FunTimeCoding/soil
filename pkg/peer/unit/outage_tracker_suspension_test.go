package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/absent"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/peer/outage_tracker"
	"github.com/funtimecoding/soil/pkg/peer/unit/switchable_suspension"
	"github.com/funtimecoding/soil/pkg/time/clock_tester"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"os"
	"testing"
	"time"
)

func TestOutageRestartsItsClockAtResume(t *testing.T) {
	c := clock_tester.New(timeConstant.ClockTesterStart)
	m := memory.New()
	d := switchable_suspension.New()
	r := outage_tracker.New(m).WithClock(c.Now).WithSuspension(d)
	r.Observe("romeo", outage_tester.RefusedDial())
	c.Advance(9 * time.Hour)
	d.Resume(c.Now())
	c.Advance(4 * time.Minute)
	r.Observe("romeo", outage_tester.RefusedDial())
	assert.Count(t, 0, m.Events())
	c.Advance(2 * time.Minute)
	r.Observe("romeo", outage_tester.RefusedDial())
	assert.Count(t, 1, m.Events())
}

func TestAbsentDeviceIsDetachedNotOutage(t *testing.T) {
	c := clock_tester.New(timeConstant.ClockTesterStart)
	m := memory.New()
	r := outage_tracker.New(m).WithClock(c.Now)
	since := c.Now()
	r.Observe("sierra", absent.New(os.ErrNotExist))
	c.Advance(72 * time.Hour)
	r.Observe("sierra", absent.New(os.ErrNotExist))
	assert.Count(t, 0, m.Events())
	down, _ := r.Unreachable("sierra")
	assert.False(t, down)
	detached, h := r.Detached("sierra")
	assert.True(t, detached)
	assert.True(t, since.Equal(h.StartTime))
	r.Observe("sierra", nil)
	detached, _ = r.Detached("sierra")
	assert.False(t, detached)
}
