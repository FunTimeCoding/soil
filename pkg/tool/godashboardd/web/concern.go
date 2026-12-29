package web

import (
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/web/concern_page"
	"github.com/funtimecoding/soil/pkg/web/extended"
	"maragu.dev/gomponents/html"
	"net/http"
	"time"
)

func (s *Server) concern(
	w http.ResponseWriter,
	_ *http.Request,
) {
	s.view.RenderPage(
		w,
		constant.ConcernTitle,
		constant.ConcernPath,
		html.Div(
			extended.StreamSwap(constant.ConcernEvent),
			concern_page.Board(s.overview.Board(), time.Now()),
		),
	)
}
