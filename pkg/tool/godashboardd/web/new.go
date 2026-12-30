package web

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/service/concern_overview"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/service/link_board"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/types/board_definition"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"github.com/funtimecoding/soil/pkg/web/layout/navigation_item"
	"github.com/funtimecoding/soil/pkg/web/palette"
	"github.com/funtimecoding/soil/pkg/web/service_icon"
	"github.com/funtimecoding/soil/pkg/web/view"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func New(
	v *link_board.Service,
	o *concern_overview.Service,
	b *board_definition.Definition,
	n face.EventNotifier,
	f face.Reporter,
) *Server {
	var links []*palette.Command

	for _, entry := range b.Entries() {
		links = append(
			links,
			palette.NewCommand(
				entry.Label,
				entry.Link,
				webConstant.PaletteLink,
			),
		)
	}

	return &Server{
		board:    b,
		service:  v,
		overview: o,
		notifier: n,
		reporter: f,
		view: view.New(
			layout.New(
				constant.Identity,
				webConstant.ThemeSentinel,
				service_icon.Gauge,
			).
				WithStyle(constant.InlineStyle).
				WithCommands(
					func(context.Context) []*palette.Command { return links },
				).
				WithLiveEndpoint(webConstant.LivePath).
				WithItems(
					navigation_item.New(
						constant.ConcernPath,
						constant.ConcernTitle,
					),
					navigation_item.New(
						constant.HeatmapPath,
						constant.HeatmapTitle,
					),
				).
				WithFooter(
					html.Script(gomponents.Raw(constant.BeaconScript)),
				),
		),
	}
}
