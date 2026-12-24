package web

import (
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/web/whitelist_page"
	"github.com/funtimecoding/soil/pkg/web/component"
	"github.com/funtimecoding/soil/pkg/web/extended"
	"github.com/funtimecoding/soil/pkg/web/form"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) whitelistPage(
	w http.ResponseWriter,
	r *http.Request,
) {
	table := s.whitelistTable(r.Context())
	s.view.RenderPage(
		w,
		constant.WhitelistTitle,
		constant.WhitelistPath,
		html.H1(gomponents.Text(constant.WhitelistTitle)),
		component.Alert(form.PageError(r)),
		html.Div(extended.StreamSwap(constant.WhitelistEvent), table),
		whitelist_page.KeepForm(
			r.URL.Query(),
			form.Failed(r, constant.KeepForm),
		),
	)
}
