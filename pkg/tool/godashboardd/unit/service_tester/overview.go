package service_tester

import (
	"github.com/funtimecoding/soil/pkg/event/notifier"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/service/concern_overview"
)

func (o *Tester) Overview() *concern_overview.Service {
	o.t.Helper()

	if o.overview != nil {
		return o.overview
	}

	g := peer.New(
		constant.PrometheusPeer,
		o.Prometheus.Address(),
		o.Prometheus,
		logger.New(o.t.Context()),
		o.Reporter,
	)
	o.t.Cleanup(g.Close)
	o.overview = concern_overview.New(
		o.Prometheus,
		g,
		o.Concern,
		notifier.New(),
	)

	return o.overview
}
