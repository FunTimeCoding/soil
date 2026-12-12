package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/constant"
	"net/http"
	"net/url"
)

func (s *Server) deleteGroupSubmit(
	w http.ResponseWriter,
	r *http.Request,
) {
	errors.PanicOnError(r.ParseForm())

	if e := s.service.DeleteGroup(
		r.Context(),
		r.FormValue(constant.NameField),
	); e != nil {
		s.view.AnswerForm(w, r, s.reporter, e, constant.GroupPath, url.Values{})

		return
	}

	http.Redirect(w, r, constant.GroupPath, http.StatusSeeOther)
}
