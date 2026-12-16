package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"net/http"
)

func (s *Server) releaseSubmit(
	w http.ResponseWriter,
	r *http.Request,
) {
	errors.PanicOnError(r.ParseForm())
	e := s.whitelist.Release(r.FormValue(constant.DomainField))

	if e != nil {
		s.view.AnswerForm(w, r, s.reporter, e, constant.WhitelistPath, nil)

		return
	}

	http.Redirect(w, r, constant.WhitelistPath, http.StatusSeeOther)
}
