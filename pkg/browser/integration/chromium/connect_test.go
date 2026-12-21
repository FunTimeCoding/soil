//go:build browser

package chromium

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/browser/chromium"
	"github.com/funtimecoding/soil/pkg/browser/integration/chromium/base"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"testing"
)

func TestClientBuiltBeforeBrowserConnectsOnFirstNeed(t *testing.T) {
	s := base.New(t)
	s.Stop()
	c := chromium.New("localhost", s.Port)
	c.Start(t.Context())
	defer c.Close()
	_, e := c.Targets(t.Context())
	assert.String(t, "unreachable", classify.Class(e))
	s.Start(t.Context())
	_, f := c.Targets(t.Context())
	assert.NoError(t, f)
}

func TestClientComesBackAfterBrowserRestarts(t *testing.T) {
	s := base.New(t)
	_, e := s.Client.Targets(t.Context())
	assert.NoError(t, e)
	s.Stop()
	_, f := s.Client.Targets(t.Context())
	assert.String(t, "unreachable", classify.Class(f))
	s.Start(t.Context())
	_, g := s.Client.Targets(t.Context())
	assert.NoError(t, g)
}
