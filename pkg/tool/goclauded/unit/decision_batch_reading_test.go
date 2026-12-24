package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/batch_reading_tester"
	"testing"
	"time"
)

func TestSettledInputsAreSent(t *testing.T) {
	now := time.Now()
	assert.String(
		t,
		"send",
		string(batch_reading_tester.Settled(now).Action(now)),
	)
}

func TestNothingUnpulsedDrops(t *testing.T) {
	now := time.Now()
	r := batch_reading_tester.Settled(now)
	r.Unpulsed = 0
	assert.String(t, "drop", string(r.Action(now)))
}

func TestClosedSessionDrops(t *testing.T) {
	now := time.Now()
	r := batch_reading_tester.Settled(now)
	r.Closed = true
	assert.String(t, "drop", string(r.Action(now)))
}

func TestFreshInputHoldsForQuietWindow(t *testing.T) {
	now := time.Now()
	r := batch_reading_tester.Settled(now)
	r.NewestInputTime = now.Add(-time.Minute)
	assert.String(t, "hold", string(r.Action(now)))
}

func TestNewInputsCannotHoldPastCeiling(t *testing.T) {
	now := time.Now()
	r := batch_reading_tester.Settled(now)
	r.NewestInputTime = now.Add(-time.Second)
	r.OldestInputTime = now.Add(-constant.BatchMaximumHold - time.Minute)
	assert.String(t, "send", string(r.Action(now)))
}
