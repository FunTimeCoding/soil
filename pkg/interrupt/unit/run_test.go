package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/interrupt"
	"testing"
)

func TestRunHandsLiveRootAndStopsItAfter(t *testing.T) {
	var root context.Context
	interrupt.Run(
		func(x context.Context) {
			assert.FatalOnError(t, x.Err())
			root = x
		},
	)
	assert.Error(t, root.Err())
}

func TestRunDaemonHandsLiveRootAndStopsItAfter(t *testing.T) {
	var root context.Context
	interrupt.RunDaemon(
		func(x context.Context) {
			assert.FatalOnError(t, x.Err())
			root = x
		},
	)
	assert.Error(t, root.Err())
}
