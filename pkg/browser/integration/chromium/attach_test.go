//go:build browser

package chromium

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/browser/chromium/protocol"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/integration/chromium/base"
	"testing"
)

func TestProtocolSecondCallOnFreshTargetCompletes(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	p := protocol.NewIdentifier(
		s.Client,
		identifier,
	).WithTimeout(constant.ChromiumFixtureEventTimeout)
	assert.FatalOnError(t, p.ResumePage(t.Context()))
	var sum int
	assert.FatalOnError(
		t,
		p.Evaluate(t.Context(), constant.ChromiumFixtureSum, &sum),
	)
	assert.Integer(t, 2, sum)
}

func TestProtocolCallAfterNeedReloadCompletes(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	p := protocol.NewIdentifier(
		s.Client,
		identifier,
	).WithTimeout(constant.ChromiumFixtureEventTimeout)
	p.NeedReload(t.Context(), s.Locator(constant.ChromiumFixtureQuietRoute))
	var sum int
	assert.FatalOnError(
		t,
		p.Evaluate(t.Context(), constant.ChromiumFixtureSum, &sum),
	)
	assert.Integer(t, 2, sum)
}

func TestProtocolCallAfterActivateCompletes(t *testing.T) {
	s := base.New(t)
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	s.Client.Activate(t.Context(), identifier)
	var sum int
	assert.FatalOnError(
		t,
		protocol.NewIdentifier(
			s.Client,
			identifier,
		).WithTimeout(constant.ChromiumFixtureEventTimeout).Evaluate(
			t.Context(),
			constant.ChromiumFixtureSum,
			&sum,
		),
	)
	assert.Integer(t, 2, sum)
}
