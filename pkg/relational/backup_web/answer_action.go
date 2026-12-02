package backup_web

import (
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (s *Server) answerAction(
	w http.ResponseWriter,
	r *http.Request,
	instance string,
	e error,
	success string,
) {
	if e != nil && !refused(e) {
		s.view.Answer(w, r, s.reporter, e)

		return
	}

	var alert string

	if e != nil {
		alert = e.Error()
	}

	region, f := s.region(r.Context(), instance, alert)

	if f != nil {
		s.view.Answer(w, r, s.reporter, f)

		return
	}

	if e != nil {
		s.view.RenderFragment(w, region)

		return
	}

	s.view.RenderStatusFragment(
		w,
		region,
		success,
		webConstant.LayoutStatusSuccess,
	)
}
