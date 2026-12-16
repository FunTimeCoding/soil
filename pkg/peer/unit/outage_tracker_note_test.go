package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/peer/outage_tracker"
	"github.com/funtimecoding/soil/pkg/time/clock_tester"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
	"time"
)

func TestNotedOutageLogsItsEdgesButNeverReports(t *testing.T) {
	c := clock_tester.New(timeConstant.ClockTesterStart)
	m := memory.New()
	r := outage_tracker.New(m).WithClock(c.Now)
	down, e := r.Note("ilo", outage_tester.RefusedDial())
	assert.FatalOnError(t, e)
	assert.NotNil(t, down)
	c.Advance(time.Hour)
	again, f := r.Note("ilo", outage_tester.RefusedDial())
	assert.FatalOnError(t, f)
	assert.Nil(t, again)
	assert.Count(t, 0, m.Events())
	up, g := r.Note("ilo", nil)
	assert.FatalOnError(t, g)
	assert.NotNil(t, up)
}

func TestNotedRefusalComesBackOncePerReason(t *testing.T) {
	m := memory.New()
	r := outage_tracker.New(m)
	_, e := r.Note("ilo", errors.Format("iLO error", "0x003C"))
	assert.Error(t, e)
	_, f := r.Note("ilo", errors.Format("iLO error", "0x003C"))
	assert.FatalOnError(t, f)
	_, g := r.Note("ilo", errors.Format("iLO error", "0x0004"))
	assert.Error(t, g)
	down, _ := r.Down("ilo")
	assert.False(t, down)
	assert.Count(t, 0, m.Events())
}
