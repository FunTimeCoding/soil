package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/catalog"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/constant"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/service"
)

func (o *Tester) Service() *service.Service {
	if o.service == nil {
		l := logger.New(o.t.Context())
		g := peer.New(
			constant.PeerName,
			constant.FixtureAddress,
			o.Client,
			l,
			o.Reporter,
		).WithBackoff(constant.FixtureProbe, constant.FixtureProbe)
		g.Start()
		o.t.Cleanup(g.Close)
		o.service = service.New(
			o.Client,
			g,
			catalog.Load(fixture.Path(systemConstant.GrafanaPath)),
			l,
		)
	}

	return o.service
}
