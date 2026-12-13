package web

import (
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (s *Server) expireSubmit(
	w http.ResponseWriter,
	r *http.Request,
) {
	identifier := r.PathValue(constant.IdentifierParameter)
	instance, okay := s.overview.Current().SilenceOrigin[identifier]

	if !okay {
		s.view.Answer(
			w,
			r,
			s.reporter,
			not_found.Format("no active silence %s", identifier),
		)

		return
	}

	if e := s.alerts.DeleteSilence(r.Context(), instance, identifier); e != nil {
		s.view.Answer(w, r, s.reporter, e)

		return
	}

	s.overview.Refresh(r.Context())
	http.Redirect(w, r, webConstant.RootPath, http.StatusSeeOther)
}
