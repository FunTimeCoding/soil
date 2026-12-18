package web

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/route"
)

func (s *Server) Mount(g *guard.Mux) {
	s.view.Mount(g)
	g.Session(route.Get(webConstant.RootPattern), s.dashboard)
	g.Session(route.Get(constant.WorkloadsPath), s.workloads)
	g.Session(route.Get(constant.LeasesPath), s.leases)
	g.Session(route.Get(constant.DependenciesPath), s.dependencies)
	g.Session(
		route.Get(
			constant.HostsPath,
			"/{",
			constant.KindParameter,
			"}/{",
			constant.NameParameter,
			"}",
		),
		s.hostDetail,
	)
}
