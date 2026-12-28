package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"testing"
	"time"
)

func TestPaceDecidesEachDelay(t *testing.T) {
	pace := time.Hour
	c := operation_clock.New(
		"alfa",
		func(context.Context) []error { return nil },
		logger.New(t.Context()),
		memory.New(),
		time.Minute,
	).
		WithPace(func() time.Duration { return pace })
	defer c.Close()
	now := time.Date(2026, time.May, 4, 7, 30, 0, 0, time.UTC)
	assert.Any(t, time.Hour, c.Delay(now))
	pace = 10 * time.Second
	assert.Any(t, 10*time.Second, c.Delay(now))
}
