package server

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) renderLoggedOut(
	w http.ResponseWriter,
	message string,
) {
	s.view.RenderPage(
		w,
		constant.LogoutTitle,
		constant.EndSessionPath,
		html.P(gomponents.Text(message)),
	)
}
