package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/web/form"
	"net/http"
)

func (s *Server) cookieKeepSubmit(
	w http.ResponseWriter,
	r *http.Request,
) {
	errors.PanicOnError(r.ParseForm())
	e := s.whitelist.Keep(r.FormValue(constant.DomainField))

	if e != nil && classify.Reportable(e) {
		s.view.Answer(w, r, s.reporter, e)

		return
	}

	if e != nil {
		form.Redirect(w, r, constant.CookiesPath, e.Error(), nil)

		return
	}

	http.Redirect(w, r, constant.CookiesPath, http.StatusSeeOther)
}
