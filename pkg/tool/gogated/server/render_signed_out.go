package server

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) renderSignedOut(
	w http.ResponseWriter,
	message string,
) {
	s.view.RenderPage(
		w,
		constant.SignOutTitle,
		constant.LogoutPath,
		html.P(gomponents.Text(message)),
	)
}
