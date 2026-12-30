package web

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/service"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/layout"
	"github.com/funtimecoding/soil/pkg/web/layout/navigation_item"
	"github.com/funtimecoding/soil/pkg/web/palette"
	"github.com/funtimecoding/soil/pkg/web/service_icon"
	"github.com/funtimecoding/soil/pkg/web/view"
)

func New(
	v *service.Service,
	f face.Reporter,
) *Server {
	return &Server{
		service:  v,
		reporter: f,
		view: view.New(
			layout.New(
				constant.Identity,
				webConstant.ThemeSentinel,
				service_icon.Certificate,
			).
				WithCommands(
					func(context.Context) []*palette.Command {
						return []*palette.Command{
							palette.NewCommand(
								constant.CreateAuthorityTitle,
								constant.CreateAuthorityPath,
								webConstant.PaletteAction,
							),
							palette.NewCommand(
								constant.IssueCertificateTitle,
								constant.IssueCertificatePath,
								webConstant.PaletteAction,
							),
							palette.NewCommand(
								constant.RootTitle,
								constant.RootPath,
								webConstant.PaletteAction,
							),
						}
					},
				).
				WithItems(
					navigation_item.New(
						constant.AuthoritiesPath,
						constant.AuthoritiesTitle,
					),
					navigation_item.New(
						constant.CertificatesPath,
						constant.CertificatesTitle,
					),
				),
		),
	}
}
