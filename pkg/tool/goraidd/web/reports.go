package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/web/report_page"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) reports(
	w http.ResponseWriter,
	r *http.Request,
) {
	reports, e := s.service.Reports()
	errors.Panic(e)
	raids, f := s.service.ReportedRaids(r.Context())

	if f != nil {
		s.view.Answer(w, r, s.reporter, f)

		return
	}

	if s.view.IsExtendedRequest(r) {
		s.view.RenderFragment(w, report_page.Table(reports, raids))

		return
	}

	s.view.RenderPage(
		w,
		constant.ReportsTitle,
		constant.ReportsPath,
		html.H1(gomponents.Text("Generated Reports")),
		report_page.Table(reports, raids),
	)
}
