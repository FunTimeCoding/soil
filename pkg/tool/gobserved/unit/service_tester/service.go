package service_tester

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/service/dashboard"
)

func (o *Tester) Service() *dashboard.Service {
	if o.service == nil {
		l := logger.New(o.t.Context())
		g := peer.New(
			constant.PeerName,
			constant.FixtureAddress,
			o.Client,
			l,
			o.Reporter,
		).WithBackoff(constant.FixtureProbe, constant.FixtureProbe)
		g.Start(o.t.Context())
		o.t.Cleanup(g.Close)
		o.service = dashboard.New(o.Client, g, o.Dashboards(), o.Instance, l)
	}

	return o.service
}
