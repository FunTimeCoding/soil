package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/web/form"
	"net/http"
	"net/url"
)

func (s *Server) keepSubmit(
	w http.ResponseWriter,
	r *http.Request,
) {
	errors.PanicOnError(r.ParseForm())
	domain := r.FormValue(constant.DomainField)
	e := s.whitelist.Keep(domain)

	if e != nil && classify.Reportable(e) {
		s.view.Answer(w, r, s.reporter, e)

		return
	}

	if e != nil {
		form.IdentifierRedirect(
			w,
			r,
			constant.WhitelistPath,
			constant.KeepForm,
			e.Error(),
			url.Values{constant.DomainField: {domain}},
		)

		return
	}

	http.Redirect(w, r, constant.WhitelistPath, http.StatusSeeOther)
}
