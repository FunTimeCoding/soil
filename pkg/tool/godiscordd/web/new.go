package web

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/service"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"github.com/funtimecoding/soil/pkg/web/service_icon"
	"github.com/funtimecoding/soil/pkg/web/view"
)

func New(
	v *service.Service,
	r face.Reporter,
) *Server {
	return &Server{
		service:  v,
		reporter: r,
		view: view.New(
			layout.New(
				constant.Identity,
				webConstant.ThemeWumpus,
				service_icon.Discord,
			).
				WithStyle(constant.Style),
		),
	}
}
