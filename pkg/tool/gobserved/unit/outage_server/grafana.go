package outage_server

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/base"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
)

func (o *Server) Grafana() (*model_context_server.Server, func() error) {
	o.t.Helper()
	s := base.New(o.t)
	s.Reporter = o.r
	refused := outage_tester.RefusedDial()
	s.Client.Fail(s.Client.Dashboards, refused)
	s.Client.Fail(s.Client.Dashboard, refused)
	s.Client.Fail(s.Client.AccountName, refused)

	return s.Served(), outage_tester.New(o.t).Guard(
		s.Daemon().Workers(),
		join.Colon(constant.PeerName, constant.FixtureInstance),
	).Unavailable
}
