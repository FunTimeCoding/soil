package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/errors/suspended"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/peer/unit/switchable_peer"
	"github.com/funtimecoding/soil/pkg/peer/unit/switchable_suspension"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
)

func TestSuspendedFailureIsCountedNotOutage(t *testing.T) {
	r := memory.New()
	d := switchable_suspension.New()
	d.Suspend()
	g := peer.New(
		"papa",
		"http://server.test:8080",
		switchable_peer.New(),
		logger.New(context.Background()),
		r,
	).WithSuspension(d)
	defer g.Close()
	e := g.Do(
		t.Context(),
		func(context.Context) error { return outage_tester.RefusedDial() },
	)
	assert.True(t, suspended.Is(e))
	assert.FatalOnError(t, g.Unavailable())
	assert.Integer(t, 1, int(g.Outcomes()[errorsConstant.SuspendedClass]))
	assert.Count(t, 0, r.Events())
}

func TestAwakeFailureStaysOutage(t *testing.T) {
	r := memory.New()
	g := peer.New(
		"quebec",
		"http://server.test:8080",
		switchable_peer.New(),
		logger.New(context.Background()),
		r,
	).WithSuspension(switchable_suspension.New())
	defer g.Close()
	e := g.Do(
		t.Context(),
		func(context.Context) error { return outage_tester.RefusedDial() },
	)
	assert.False(t, suspended.Is(e))
	assert.Error(t, g.Unavailable())
}
