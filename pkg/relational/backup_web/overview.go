package backup_web

import (
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) overview(
	w http.ResponseWriter,
	r *http.Request,
) {
	region, e := s.region(r.Context(), "", "")

	if e != nil {
		s.view.Answer(w, r, s.reporter, e)

		return
	}

	if s.view.IsExtendedRequest(r) {
		s.view.RenderFragment(w, region)

		return
	}

	s.view.RenderPage(
		w,
		constant.BackupsTitle,
		constant.BackupsPath,
		html.H1(gomponents.Text(constant.BackupsTitle)),
		region,
	)
}
