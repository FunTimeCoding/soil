package web

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/service/whitelist"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"github.com/funtimecoding/soil/pkg/web/layout/navigation_item"
	"github.com/funtimecoding/soil/pkg/web/service_icon"
	"github.com/funtimecoding/soil/pkg/web/view"
)

func New(
	v *whitelist.Service,
	n face.EventNotifier,
	r face.Reporter,
) *Server {
	return &Server{
		whitelist: v,
		notifier:  n,
		reporter:  r,
		view: view.New(
			layout.New(
				constant.Identity,
				webConstant.ThemeTangerine,
				service_icon.Browser,
			).
				WithItems(
					navigation_item.New(
						constant.WhitelistPath,
						constant.WhitelistTitle,
					),
					navigation_item.New(
						constant.CookiesPath,
						constant.CookiesTitle,
					),
				).
				WithLiveEndpoint(webConstant.LivePath),
		),
	}
}
