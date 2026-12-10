//go:build browser

package lifetime_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/integration/chromium/base"
	"time"
)

func (o *Tester) Cycle(s *base.Stack) {
	o.t.Helper()
	identifier := s.OpenTab(constant.ChromiumFixtureQuietRoute)
	assert.StringContains(o.t, "quiet", s.Body(identifier))
	assert.FatalOnError(o.t, s.Client.CloseTab(o.t.Context(), identifier))

	for range 50 {
		if !s.TabAlive(identifier) {
			return
		}

		time.Sleep(100 * time.Millisecond)
	}

	o.t.Fatalf("tab %s never went away", identifier)
}
