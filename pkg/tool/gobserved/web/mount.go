package web

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"github.com/funtimecoding/soil/pkg/web/route"
)

func (s *Server) Mount(g *guard.Mux) {
	s.view.Mount(g)
	g.SessionOrOpen(route.Get(webConstant.RootPattern), s.alert)
	g.SessionOrOpen(route.Get(constant.MetricsPath), s.directory)
	g.SessionOrOpen(route.Get(constant.HistoryPath), s.historyPage)
	g.SessionOrOpen(route.Get(constant.HistoryRegionPath), s.historyRegion)
	g.SessionOrOpen(route.Get(constant.TargetPath), s.target)
	g.SessionOrOpen(route.Get(webConstant.LivePath), s.event())
	g.SessionOrOpen(
		route.Get(constant.AlertPath, "/{", constant.FingerprintParameter, "}"),
		s.alertDetail,
	)
	g.SessionOrOpen(
		route.Get(
			constant.AlertPath,
			"/{",
			constant.FingerprintParameter,
			"}",
			constant.ChartSuffix,
		),
		s.alertChart,
	)
	g.SessionOrOpen(
		route.Get(
			constant.AlertPath,
			"/{",
			constant.FingerprintParameter,
			"}",
			constant.AlertLogSuffix,
		),
		s.alertLog,
	)
	g.SessionOrOpen(
		route.Get(
			constant.AlertPath,
			"/{",
			constant.FingerprintParameter,
			"}",
			constant.HistorySuffix,
		),
		s.alertHistory,
	)
	g.SessionOrOpen(
		route.Post(
			constant.AlertPath,
			"/{",
			constant.FingerprintParameter,
			"}",
			constant.SilencePath,
		),
		s.silenceSubmit,
	)
	g.SessionOrOpen(
		route.Post(
			constant.SilencePath,
			"/{",
			constant.IdentifierParameter,
			"}",
			constant.ExpireSuffix,
		),
		s.expireSubmit,
	)
}
