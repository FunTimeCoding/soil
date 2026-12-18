package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/mock_runner"
	"github.com/funtimecoding/soil/pkg/provision/unit/pause_tester"
	"testing"
	"time"
)

func TestClientPausesReadsAndResumes(t *testing.T) {
	c := pause_tester.Client(t, mock_runner.New())
	end := time.Now().Add(time.Hour).Truncate(time.Second)
	p, e := c.PostPause(t.Context(), "provider jump", &end)
	assert.FatalOnError(t, e)
	assert.String(t, "provider jump", p.Reason)
	assert.True(t, p.Until.Equal(end))
	s, f := c.GetStatus(t.Context())
	assert.FatalOnError(t, f)
	assert.String(t, "provider jump", s.Pause.Reason)
	assert.FatalOnError(t, c.DeletePause(t.Context()))
	r, g := c.GetStatus(t.Context())
	assert.FatalOnError(t, g)
	assert.Nil(t, r.Pause)
}

func TestClientPauseRefusalKeepsItsClass(t *testing.T) {
	c := pause_tester.Client(
		t,
		mock_runner.New().WithFail(validation.New(constant.RunnerPauseReason)),
	)
	_, e := c.PostPause(t.Context(), "", nil)
	assert.True(t, validation.Is(e))
}
