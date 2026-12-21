package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/system/run/stream/mock_stream"
	"github.com/funtimecoding/soil/pkg/tool/goagentd/worker/agent_runner"
	"io"
	"testing"
)

func TestAgentOutlivesRunnerStartContext(t *testing.T) {
	given := make(chan context.Context, 1)
	n := agent_runner.New(
		t.TempDir(),
		func(
			x context.Context,
			_ string,
			_ io.Writer,
			_ ...string,
		) face.Stream {
			given <- x

			return mock_stream.New([]string{"alfa"}, false, nil)
		},
		logger.New(t.Context()),
		memory.New(),
	)
	defer n.Close()
	x, cancel := context.WithCancel(t.Context())
	n.Start(x)
	assert.NoError(t, n.Begin("bravo"))
	y := <-given
	cancel()
	assert.NoError(t, y.Err())
}

func TestBeginBeforeStartIsRefused(t *testing.T) {
	n := agent_runner.New(
		t.TempDir(),
		func(context.Context, string, io.Writer, ...string) face.Stream {
			return mock_stream.New(nil, false, nil)
		},
		logger.New(t.Context()),
		memory.New(),
	)
	defer n.Close()
	assert.True(t, unavailable.Is(n.Begin("alfa")))
}
