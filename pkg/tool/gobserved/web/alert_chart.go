package web

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/web/alert_page"
	"maragu.dev/gomponents"
	"net/http"
	"time"
)

func (s *Server) alertChart(
	w http.ResponseWriter,
	r *http.Request,
) {
	charts, e := s.overview.AlertCharts(
		r.Context(),
		r.PathValue(constant.FingerprintParameter),
		time.Now(),
	)

	if not_found.Is(e) {
		s.view.RenderFragment(w, gomponents.Group(nil))

		return
	}

	if e != nil {
		s.view.RenderFragment(w, alert_page.Unanswered())

		return
	}

	s.view.RenderFragment(w, alert_page.Charts(charts))
}
