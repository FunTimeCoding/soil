package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/web/form"
	"net/http"
)

func (s *Server) releaseSubmit(
	w http.ResponseWriter,
	r *http.Request,
) {
	errors.PanicOnError(r.ParseForm())
	e := s.whitelist.Release(r.FormValue(constant.DomainField))

	if e != nil && classify.Reportable(e) {
		s.view.Answer(w, r, s.reporter, e)

		return
	}

	if e != nil {
		form.Redirect(w, r, constant.WhitelistPath, e.Error(), nil)

		return
	}

	http.Redirect(w, r, constant.WhitelistPath, http.StatusSeeOther)
}
