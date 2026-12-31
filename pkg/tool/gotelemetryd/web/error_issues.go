package web

import (
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/web/error_page"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) errorIssues(
	w http.ResponseWriter,
	r *http.Request,
) {
	result, e := s.issue.Issues(r.Context())

	if e != nil {
		s.view.Answer(w, r, s.reporter, e)

		return
	}

	s.view.RenderPage(
		w,
		constant.ErrorsTitle,
		constant.ErrorsPath,
		html.H1(gomponents.Text(constant.ErrorsTitle)),
		error_page.Table(result),
	)
}
