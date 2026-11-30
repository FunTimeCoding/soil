package cleaner_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/service/cleaner"
)

func (o *Tester) Service() *cleaner.Service {
	o.t.Helper()

	if o.service == nil {
		g := peer.New(
			constant.LadybirdPeer,
			o.Client.Address(),
			o.Client,
			logger.New(o.t.Context()),
			memory.New(),
		)
		o.t.Cleanup(g.Close)
		o.service = cleaner.New(o.Client, g, o.Whitelist.Service(), o.Tabs.Map)
	}

	return o.service
}
