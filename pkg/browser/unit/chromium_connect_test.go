package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/browser/chromium"
	"github.com/funtimecoding/soil/pkg/browser/chromium/protocol"
	"github.com/funtimecoding/soil/pkg/browser/chromium/scope"
	"github.com/funtimecoding/soil/pkg/browser/unit/chromium_tester"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestNewClientNeverDialsBrowser(t *testing.T) {
	c := chromium.New("localhost", chromium_tester.ClosedPort(t))
	c.Start(t.Context())
	defer c.Close()
	_, e := c.Targets(t.Context())
	assert.String(t, "unreachable", classify.Class(e))
}

func TestPageAnswersBrowserThatIsDown(t *testing.T) {
	c := chromium.New("localhost", chromium_tester.ClosedPort(t))
	c.Start(t.Context())
	defer c.Close()
	_, e := protocol.NewIdentifier(c, "alfa").Body(t.Context())
	assert.String(t, "unreachable", classify.Class(e))
}

func TestCancelledCallerNeverReachesChromium(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer(`[]`))
	c := chromium.New(upstream_server.HostPort(t, s.URL))
	defer c.Close()
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := c.Tabs(x)
	assert.ErrorIs(t, e, context.Canceled)
	assert.Integer(t, 0, s.Count())
}

func TestWithinEndsWithCaller(t *testing.T) {
	x, cancel := context.WithCancel(t.Context())
	y, done := scope.Within(x, t.Context())
	defer done()
	assert.NoError(t, y.Err())
	cancel()
	<-y.Done()
	assert.ErrorIs(t, y.Err(), context.Canceled)
	assert.NoError(t, t.Context().Err())
}

func TestWithinOfCancelledCallerIsDone(t *testing.T) {
	x, cancel := context.WithCancel(t.Context())
	cancel()
	y, done := scope.Within(x, t.Context())
	defer done()
	assert.ErrorIs(t, y.Err(), context.Canceled)
}
