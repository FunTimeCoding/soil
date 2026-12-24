package outage_server

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/base"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
)

func (o *Server) Prometheus() (*model_context_server.Server, func() error) {
	o.t.Helper()
	s := base.New(o.t, base.WithSkipGrafana(), base.WithMetric())
	s.Reporter = o.r
	s.Metric.Alfa().Failure = outage_tester.RefusedDial()

	return s.Served(), outage_tester.New(o.t).Guard(
		s.Daemon().Workers(),
		join.Colon(constant.InstancePeer, "alfa"),
	).Unavailable
}
