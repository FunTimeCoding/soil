package outage_server

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/base"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
)

func (o *Server) Alertmanager(peer string) (*model_context_server.Server, func() error) {
	o.t.Helper()
	s := base.New(o.t, base.WithSkipGrafana(), base.WithAlert())
	s.Reporter = o.r

	switch peer {
	case constant.AlertmanagerPeer:
		s.Alert.Alfa().Alertmanager.Fail(outage_tester.RefusedDial())
	case constant.PrometheusPeer:
		s.Alert.Alfa().Prometheus.Failure = outage_tester.RefusedDial()
	}

	return s.Served(), outage_tester.New(o.t).Guard(
		s.Daemon().Workers(),
		join.Colon(peer, "alfa"),
	).Unavailable
}
