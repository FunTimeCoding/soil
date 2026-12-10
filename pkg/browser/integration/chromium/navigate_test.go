//go:build browser

package chromium

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/browser/chromium/protocol"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/integration/chromium/base"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"testing"
)

func TestUnresolvableHostNotFound(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	e := protocol.NewIdentifier(s.Client, identifier).Navigate(
		t.Context(),
		"https://host.invalid/",
	)
	assert.True(t, not_found.Is(e))
	assert.String(
		t,
		"page not loaded: https://host.invalid/: net::ERR_NAME_NOT_RESOLVED",
		e.Error(),
	)
}
