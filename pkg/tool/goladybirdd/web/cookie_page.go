package web

import (
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/web/component"
	"github.com/funtimecoding/soil/pkg/web/extended"
	"github.com/funtimecoding/soil/pkg/web/form"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) cookiePage(
	w http.ResponseWriter,
	r *http.Request,
) {
	table := s.cookieTable(r.Context())
	s.view.RenderPage(
		w,
		constant.CookiesTitle,
		constant.CookiesPath,
		html.H1(gomponents.Text(constant.CookiesTitle)),
		html.P(
			html.Small(
				gomponents.Text(
					"Read from the profile's database, which Ladybird writes every 30 seconds - a new cookie can be missing and a cleaned one linger for as long.",
				),
			),
		),
		component.Alert(form.PageError(r)),
		html.Div(extended.StreamSwap(constant.CookiesEvent), table),
	)
}
