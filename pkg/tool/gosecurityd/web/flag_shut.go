package web

import (
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/remediation_subject"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/web/flag_page"
	"net/http"
)

func (s *Server) flagShut(
	w http.ResponseWriter,
	r *http.Request,
) {
	row, e := s.overview.Flagged(
		r.Context(),
		remediation_subject.Subject(
			r.URL.Query().Get(generativeConstant.ParameterIdentifier),
		),
	)

	if e != nil {
		s.view.Answer(w, r, s.reporter, e)

		return
	}

	c, f := s.flagHits(r.Context(), row)

	if f != nil {
		s.view.Answer(w, r, s.reporter, f)

		return
	}

	s.view.RenderFragment(w, flag_page.Closed(row, c))
}
