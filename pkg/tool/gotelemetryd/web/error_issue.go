package web

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/web/error_page"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
	"strconv"
)

func (s *Server) errorIssue(
	w http.ResponseWriter,
	r *http.Request,
) {
	text := r.URL.Query().Get(generativeConstant.ParameterIdentifier)
	identifier, e := strconv.ParseUint(text, 10, 32)

	if e != nil {
		s.view.Answer(
			w,
			r,
			s.reporter,
			validation.New("identifier is not a number: %q", text),
		)

		return
	}

	i, f := s.issue.Issue(r.Context(), uint(identifier))

	if f != nil {
		s.view.Answer(w, r, s.reporter, f)

		return
	}

	s.view.RenderPage(
		w,
		i.Title,
		constant.ErrorsPath,
		html.H1(gomponents.Text(i.Title)),
		error_page.Facts(i),
		error_page.Exceptions(i.Report.Exceptions),
		error_page.Contexts(i.Report.Contexts),
	)
}
