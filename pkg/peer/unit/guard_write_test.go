package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/peer/unit/switchable_peer"
	"testing"
)

func TestWriteOfCallerGoneStillRuns(t *testing.T) {
	g := peer.New(
		"hotel",
		"http://server.test:8080",
		switchable_peer.New(),
		logger.New(context.Background()),
		memory.New(),
	)
	defer g.Close()
	x, cancel := context.WithCancel(t.Context())
	cancel()
	assert.FatalOnError(
		t,
		g.Write(x, func(y context.Context) error { return y.Err() }),
	)
}

func TestGuardedWriteOfCallerGoneHandsBackValue(t *testing.T) {
	g := peer.New(
		"india",
		"http://server.test:8080",
		switchable_peer.New(),
		logger.New(context.Background()),
		memory.New(),
	)
	defer g.Close()
	x, cancel := context.WithCancel(t.Context())
	cancel()
	result, e := peer.GuardedWrite(
		x,
		g,
		func(y context.Context) (string, error) { return "juliett", y.Err() },
	)
	assert.FatalOnError(t, e)
	assert.String(t, "juliett", result)
}
