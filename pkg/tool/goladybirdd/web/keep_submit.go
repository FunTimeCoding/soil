package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"net/http"
	"net/url"
)

func (s *Server) keepSubmit(
	w http.ResponseWriter,
	r *http.Request,
) {
	errors.Panic(r.ParseForm())
	domain := r.FormValue(constant.DomainField)
	e := s.whitelist.Keep(r.Context(), domain)

	if e != nil {
		s.view.AnswerIdentifiedForm(
			w,
			r,
			s.reporter,
			e,
			constant.WhitelistPath,
			constant.KeepForm,
			url.Values{constant.DomainField: {domain}},
		)

		return
	}

	http.Redirect(w, r, constant.WhitelistPath, http.StatusSeeOther)
}
