//go:build browser

package chromium

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/browser/chromium/protocol"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/integration/chromium/base"
	"github.com/funtimecoding/soil/pkg/errors/timeout"
	"testing"
	"time"
)

func TestNeedReloadNotForLoadedPage(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	p := protocol.NewIdentifier(s.Client, identifier)
	assert.False(
		t,
		p.NeedReload(
			t.Context(),
			s.Locator(constant.ChromiumFixtureQuietRoute),
		),
	)
}

func TestNeedReloadNotForResourcePageNeverLoaded(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	p := protocol.NewIdentifier(s.Client, identifier)
	assert.False(
		t,
		p.NeedReload(t.Context(), s.Locator(constant.ChromiumFixturePingRoute)),
	)
}

func TestNeedReloadForBusyRendererWithinBound(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	p := protocol.NewIdentifier(
		s.Client,
		identifier,
	).WithTimeout(constant.ChromiumFixtureCallTimeout)
	var blocked any
	assert.True(
		t,
		timeout.Is(
			p.Evaluate(
				t.Context(),
				constant.ChromiumFixtureBlockingLoop,
				&blocked,
			),
		),
	)
	start := time.Now()
	assert.True(
		t,
		p.NeedReload(
			t.Context(),
			s.Locator(constant.ChromiumFixtureQuietRoute),
		),
	)
	assert.True(t, time.Since(start) < constant.ChromiumReloadCheck+time.Second)
	var sum int
	assert.FatalOnError(
		t,
		p.WithTimeout(constant.ChromiumFixtureEventTimeout).Evaluate(
			t.Context(),
			constant.ChromiumFixtureSum,
			&sum,
		),
	)
	assert.Integer(t, 2, sum)
}

func TestNeedReloadForClosedTab(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	assert.FatalOnError(t, s.Client.CloseTab(t.Context(), identifier))
	s.AssertTabGone(identifier)
	p := protocol.NewIdentifier(s.Client, identifier)
	assert.True(
		t,
		p.NeedReload(
			t.Context(),
			s.Locator(constant.ChromiumFixtureQuietRoute),
		),
	)
}
