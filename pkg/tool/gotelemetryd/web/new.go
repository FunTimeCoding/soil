package web

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/service/issue"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/service/usage"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"github.com/funtimecoding/soil/pkg/web/layout/navigation_item"
	"github.com/funtimecoding/soil/pkg/web/service_icon"
	"github.com/funtimecoding/soil/pkg/web/view"
)

func New(
	u *usage.Service,
	i *issue.Service,
	r face.Reporter,
) *Server {
	return &Server{
		usage:    u,
		issue:    i,
		reporter: r,
		view: view.New(
			layout.New(
				constant.Identity,
				webConstant.ThemeArchive,
				service_icon.Radar,
			).
				WithItems(
					navigation_item.New(
						constant.HeatmapPath,
						constant.HeatmapTitle,
					),
					navigation_item.New(
						constant.EventsPath,
						constant.EventsTitle,
					),
					navigation_item.New(
						constant.ErrorsPath,
						constant.ErrorsTitle,
					),
				),
		),
	}
}
