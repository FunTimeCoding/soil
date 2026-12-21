package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/recovery"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"testing"
)

func TestRunContextReportsPanicWhileContextLives(t *testing.T) {
	r := memory.New()
	recovery.New(logger.New(t.Context()), r).RunContext(
		t.Context(),
		func() { panic("broken") },
	)
	assert.Count(t, 1, r.Events())
}

func TestRunContextStaysSilentOncePanicFollowsCancellation(t *testing.T) {
	r := memory.New()
	x, cancel := context.WithCancel(t.Context())
	cancel()
	recovery.New(logger.New(t.Context()), r).RunContext(
		x,
		func() { panic("cancelled fetch") },
	)
	assert.Count(t, 0, r.Events())
}
