package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"net/http"
)

func (s *Server) cookieKeepSubmit(
	w http.ResponseWriter,
	r *http.Request,
) {
	errors.PanicOnError(r.ParseForm())
	e := s.whitelist.Keep(r.FormValue(constant.DomainField))

	if e != nil {
		s.view.AnswerForm(w, r, s.reporter, e, constant.CookiesPath, nil)

		return
	}

	http.Redirect(w, r, constant.CookiesPath, http.StatusSeeOther)
}
