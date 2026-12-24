package unit

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/caller_left"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"testing"
)

func TestCallerLeavingAnswersClientClosedUncaptured(t *testing.T) {
	for _, e := range []error{
		context.Canceled,
		fmt.Errorf("raids: %w", context.Canceled),
		caller_left.New(unavailable.Format("store unavailable")),
	} {
		assert.String(t, "caller_left", classify.Class(e))
		a := classify.Answer(e)
		assert.Integer(t, 499, a.Status)
		assert.False(t, a.Captured)
		m := memory.New()
		_, event := classify.Capture(t.Context(), m, e, "")
		assert.String(t, "", event)
		assert.Count(t, 0, m.Events())
	}
}

func TestDeadlineStaysCapturedTimeout(t *testing.T) {
	assert.String(t, "timeout", classify.Class(context.DeadlineExceeded))
	assert.True(t, classify.Answer(context.DeadlineExceeded).Captured)
}
