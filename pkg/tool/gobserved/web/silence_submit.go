package web

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"slices"
	"time"
)

func (s *Server) silenceSubmit(
	w http.ResponseWriter,
	r *http.Request,
) {
	d, e := time.ParseDuration(r.FormValue(constant.SpanField))

	if e != nil || !slices.Contains(constant.SilenceSpans, d) {
		s.view.Answer(
			w,
			r,
			s.reporter,
			validation.New("a silence lasts an hour, a day or a week"),
		)

		return
	}

	fingerprint := r.PathValue(constant.FingerprintParameter)
	a, instance := s.overview.Current().FindAlert(fingerprint)

	if a == nil {
		s.view.Answer(
			w,
			r,
			s.reporter,
			not_found.Format("no firing alert %s", fingerprint),
		)

		return
	}

	matchers, f := narrow(a.Labels)

	if f == nil {
		_, f = s.alerts.CreateSilence(
			r.Context(),
			instance,
			a.Name,
			matchers,
			constant.OverviewSilenceComment,
			d,
		)
	}

	if f != nil {
		s.view.Answer(w, r, s.reporter, f)

		return
	}

	s.overview.Refresh(r.Context())
	http.Redirect(w, r, webConstant.RootPath, http.StatusSeeOther)
}
