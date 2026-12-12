package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/constant"
	"net/http"
	"net/url"
)

func (s *Server) deleteUserSubmit(
	w http.ResponseWriter,
	r *http.Request,
) {
	errors.PanicOnError(r.ParseForm())

	if e := s.service.DeleteUser(
		r.Context(),
		r.FormValue(constant.AccountField),
	); e != nil {
		s.view.AnswerForm(w, r, s.reporter, e, constant.UserPath, url.Values{})

		return
	}

	http.Redirect(w, r, constant.UserPath, http.StatusSeeOther)
}
