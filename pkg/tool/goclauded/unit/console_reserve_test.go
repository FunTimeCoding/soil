package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/console_tester"
	"slices"
	"testing"
	"time"
)

func TestReservedCallsignBindsAtRegister(t *testing.T) {
	s := base.New(t)
	c := console_tester.New(t, s.Client())
	reserved := c.Reserve("")
	assert.True(t, reserved != "")
	assert.String(t, reserved, c.RegisterReserved("session-1", reserved))
}

func TestReservedCallsignNotDrawnForAnother(t *testing.T) {
	s := base.New(t)
	c := console_tester.New(t, s.Client())
	reserved := c.Reserve("")
	var drawn []string

	for i := 0; ; i++ {
		name := c.Register(fmt.Sprintf("fill-%d", i))

		if name == "" {
			break
		}

		drawn = append(drawn, name)
	}

	assert.False(t, slices.Contains(drawn, reserved))
	assert.String(t, reserved, c.RegisterReserved("session-1", reserved))
}

func TestLapsedReservationFreesCallsign(t *testing.T) {
	s := base.New(t)
	c := console_tester.New(t, s.Client())
	reserved := c.Reserve("")
	s.Store.Advance(2 * time.Minute)
	var drawn []string

	for i := 0; ; i++ {
		name := c.Register(fmt.Sprintf("fill-%d", i))

		if name == "" {
			break
		}

		drawn = append(drawn, name)
	}

	assert.True(t, slices.Contains(drawn, reserved))
}

func TestRegisterWithUnreservedCallsignDrawsFresh(t *testing.T) {
	s := base.New(t)
	c := console_tester.New(t, s.Client())
	taken := c.Register("session-1")
	fresh := c.RegisterReserved("session-2", taken)
	assert.True(t, fresh != "")
	assert.True(t, fresh != taken)
}

func TestResumeAnswersSessionsOwnCallsign(t *testing.T) {
	s := base.New(t)
	c := console_tester.New(t, s.Client())
	name := c.Register("session-1")
	assert.String(t, name, c.Reserve("session-1"))
}

func TestResumeRestoresReleasedCallsign(t *testing.T) {
	s := base.New(t)
	c := console_tester.New(t, s.Client())
	name := c.Register("session-1")
	s.Store.ReleaseCallsign(name)
	assert.String(t, name, c.Reserve("session-1"))
	assert.String(t, name, c.Register("session-1"))
}

func TestResumeOfTakenCallsignDrawsAnother(t *testing.T) {
	s := base.New(t)
	c := console_tester.New(t, s.Client())
	name := c.Register("session-1")
	s.Store.ReleaseCallsign(name)
	var drawn []string

	for i := 0; ; i++ {
		other := c.Register(fmt.Sprintf("fill-%d", i))

		if other == "" {
			break
		}

		drawn = append(drawn, other)
	}

	assert.True(t, slices.Contains(drawn, name))
	free := drawn[len(drawn)-1]

	if free == name {
		free = drawn[0]
	}

	s.Store.ReleaseCallsign(free)
	assert.String(t, free, c.Reserve("session-1"))
}
