package web

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/constant"
	"net/http"
	"net/url"
)

func (s *Server) createUserSubmit(
	w http.ResponseWriter,
	r *http.Request,
) {
	errors.PanicOnError(r.ParseForm())
	account := r.FormValue(constant.AccountField)
	_, e := s.service.CreateUser(
		r.Context(),
		account,
		r.FormValue(constant.NameField),
		r.FormValue(constant.SurnameField),
		r.FormValue(constant.MailField),
		r.FormValue(constant.PasswordField),
	)

	if e != nil {
		s.view.AnswerIdentifiedForm(
			w,
			r,
			s.reporter,
			e,
			constant.UserPath,
			constant.CreateUserForm,
			url.Values{
				constant.AccountField: {account},
				constant.NameField:    {r.FormValue(constant.NameField)},
				constant.SurnameField: {r.FormValue(constant.SurnameField)},
				constant.MailField:    {r.FormValue(constant.MailField)},
			},
		)

		return
	}

	http.Redirect(w, r, constant.UserPath, http.StatusSeeOther)
}
