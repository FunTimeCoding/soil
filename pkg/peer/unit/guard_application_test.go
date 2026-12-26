package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/peer/unit/switchable_peer"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"testing"
	"time"
)

func TestClosedApplicationIsDetachedNotOutage(t *testing.T) {
	r := memory.New()
	g := peer.New(
		"romeo",
		"http://localhost:8080",
		switchable_peer.New(),
		logger.New(t.Context()),
		r,
	).WithApplication()
	defer g.Close()
	e := g.Do(
		t.Context(),
		func(context.Context) error { return outage_tester.RefusedDial() },
	)
	assert.True(t, unavailable.Is(e))
	assert.StringContains(t, "romeo is not running", e.Error())
	assert.True(t, g.Detached())
	assert.NoError(t, g.Unavailable())
	assert.Integer(t, 1, int(g.Outcomes()[errorsConstant.AbsentClass]))
	assert.Count(t, 0, r.Events())
	assert.NoError(
		t,
		g.Do(t.Context(), func(context.Context) error { return nil }),
	)
	assert.False(t, g.Detached())
}

func TestRefusedSocketDetachesApplication(t *testing.T) {
	a := outage_tester.New(t).RefusedAddress()
	c := requester.New(locator.NewOrigin(a)).WithBackoff(0)
	defer c.Close()
	r := memory.New()
	g := peer.New(
		"romeo",
		a,
		switchable_peer.New(),
		logger.New(t.Context()),
		r,
	).WithApplication()
	defer g.Close()
	e := g.Do(
		t.Context(),
		func(x context.Context) error {
			_, f := c.Bytes(x, request.Get("/alfa"))

			return f
		},
	)
	assert.StringContains(t, "romeo is not running", e.Error())
	assert.True(t, g.Detached())
	assert.NoError(t, g.Unavailable())
	assert.Count(t, 0, r.Events())
}

func TestHangingApplicationStaysOutage(t *testing.T) {
	g := peer.New(
		"romeo",
		"http://localhost:8080",
		switchable_peer.New(),
		logger.New(t.Context()),
		memory.New(),
	).WithApplication()
	defer g.Close()
	e := g.Attempt(
		t.Context(),
		func(context.Context) error { return context.DeadlineExceeded },
	)
	assert.True(t, unavailable.Is(e))
	assert.False(t, g.Detached())
}

func TestRefusedDaemonStaysOutage(t *testing.T) {
	g := peer.New(
		"romeo",
		"http://server.test:8080",
		switchable_peer.New(),
		logger.New(t.Context()),
		memory.New(),
	)
	defer g.Close()
	e := g.Attempt(
		t.Context(),
		func(context.Context) error { return outage_tester.RefusedDial() },
	)
	assert.True(t, unavailable.Is(e))
	assert.False(t, g.Detached())
}

func TestHangingApplicationClosedEndsOutage(t *testing.T) {
	p := switchable_peer.New()
	p.Fail(outage_tester.RefusedDial())
	g := peer.New(
		"romeo",
		"http://localhost:8080",
		p,
		logger.New(t.Context()),
		memory.New(),
	).WithApplication().WithBackoff(time.Millisecond, time.Millisecond)
	defer g.Close()
	g.Start(t.Context())
	assert.Error(
		t,
		g.Attempt(
			t.Context(),
			func(context.Context) error { return context.DeadlineExceeded },
		),
	)
	assert.Eventually(
		t,
		func() bool { return g.Detached() && g.Unavailable() == nil },
	)
}
