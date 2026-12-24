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
	errors.Panic(r.ParseForm())
	e := s.whitelist.Release(r.Context(), r.FormValue(constant.DomainField))

	if e != nil {
		s.view.AnswerForm(w, r, s.reporter, e, constant.WhitelistPath, nil)

		return
	}

	http.Redirect(w, r, constant.WhitelistPath, http.StatusSeeOther)
}
