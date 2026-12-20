package server

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) renderLogoutForm(
	w http.ResponseWriter,
	message string,
	clientIdentifier string,
	back string,
) {
	s.view.RenderPage(
		w,
		constant.LogoutTitle,
		constant.EndSessionPath,
		html.P(gomponents.Text(message)),
		html.Form(
			html.Method("post"),
			html.Action(constant.EndSessionPath),
			gomponents.If(
				back != "",
				gomponents.Group{
					hiddenInput(
						webConstant.ClientIdentifierParameter,
						clientIdentifier,
					),
					hiddenInput(webConstant.PostLogoutLocatorParameter, back),
				},
			),
			html.Button(
				html.Type("submit"),
				gomponents.Text(constant.LogoutTitle),
			),
		),
	)
}
