package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/constant"
	"net/http"
	"net/url"
)

func (s *Server) setPasswordSubmit(
	w http.ResponseWriter,
	r *http.Request,
) {
	errors.PanicOnError(r.ParseForm())
	account := r.FormValue(constant.AccountField)
	e := s.service.SetPassword(
		r.Context(),
		account,
		r.FormValue(constant.PasswordField),
	)

	if e != nil {
		s.view.AnswerIdentifiedForm(
			w,
			r,
			s.reporter,
			e,
			constant.UserPath,
			constant.PasswordForm,
			url.Values{constant.AccountField: {account}},
		)

		return
	}

	http.Redirect(w, r, constant.UserPath, http.StatusSeeOther)
}
