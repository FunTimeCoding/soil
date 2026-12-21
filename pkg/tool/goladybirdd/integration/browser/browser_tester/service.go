package browser_tester

import (
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/ladybird_option"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/external/navigation_tracker"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/option"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/service/browser"
)

func (b *Tester) Service() *browser.Service {
	b.t.Helper()

	if b.service == nil {
		o := option.New()
		o.ProfilePath = ""
		w := navigation_tracker.New(
			constant.NavigationWindow,
			constant.NavigationLimit,
		)
		p := ladybird_option.New()
		p.Event = w.Observe
		p.Events = navigation_tracker.Events()
		c := o.Client(p)
		c.Start(b.t.Context())
		b.t.Cleanup(c.Close)
		g := peer.New(
			constant.LadybirdPeer,
			c.Address(),
			c,
			logger.New(b.t.Context()),
			memory.New(),
		)
		b.t.Cleanup(g.Close)
		b.service = browser.New(c, g, w, b.t.TempDir())
	}

	return b.service
}
