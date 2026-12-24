package web

import (
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/web/raid_page"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"net/http"
)

func (s *Server) raids(
	w http.ResponseWriter,
	r *http.Request,
) {
	rows, e := s.service.Raids(r.Context())

	if e != nil {
		s.view.Answer(w, r, s.reporter, e)

		return
	}

	s.view.RenderPage(
		w,
		constant.RaidsTitle,
		constant.RaidsPath,
		html.H1(gomponents.Textf("Raids (%d)", len(rows))),
		raid_page.List(rows),
	)
}
