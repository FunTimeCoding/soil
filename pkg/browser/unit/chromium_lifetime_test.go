package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/browser/chromium"
	"github.com/funtimecoding/soil/pkg/browser/unit/chromium_tester"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"testing"
)

func TestCallBeforeStartIsRefused(t *testing.T) {
	c := chromium.New("localhost", chromium_tester.ClosedPort(t))
	defer c.Close()
	_, e := c.Targets(t.Context())
	assert.String(t, "unavailable", classify.Class(e))
}

func TestCancelledStartEndsClient(t *testing.T) {
	c := chromium.New("localhost", chromium_tester.ClosedPort(t))
	defer c.Close()
	x, cancel := context.WithCancel(t.Context())
	c.Start(x)
	cancel()
	_, e := c.Targets(t.Context())
	assert.String(t, "unavailable", classify.Class(e))
}

func TestClosedClientRefusesInsteadOfReconnecting(t *testing.T) {
	c := chromium.New("localhost", chromium_tester.ClosedPort(t))
	c.Start(t.Context())
	c.Close()
	c.Close()
	_, e := c.Targets(t.Context())
	assert.String(t, "unavailable", classify.Class(e))
}

func TestNeverStartedClientCloses(t *testing.T) {
	c := chromium.New("localhost", chromium_tester.ClosedPort(t))
	c.Close()
	c.Close()
}
