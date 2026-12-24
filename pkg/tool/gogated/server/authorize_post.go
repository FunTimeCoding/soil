package server

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"net/http"
)

func (s *Server) authorizePost(
	w http.ResponseWriter,
	r *http.Request,
) {
	cookie, e := r.Cookie(constant.CookieName)

	if e != nil {
		http.Error(w, "missing login session", http.StatusBadRequest)

		return
	}

	session, e := s.service.GetLoginSession(r.Context(), cookie.Value)

	if e != nil {
		s.view.Answer(w, r, s.reporter, e)

		return
	}

	if session == nil {
		http.Error(w, "invalid or expired login session", http.StatusBadRequest)

		return
	}

	errors.Panic(r.ParseForm())
	mail := r.FormValue(constant.MailField)
	password := r.FormValue(constant.PasswordField)
	source := r.FormValue(constant.SourceField)

	if source == "" {
		source = s.defaultSource()
	}

	u, e := s.service.AuthenticateUser(r.Context(), mail, password, source)

	switch {
	case unavailable.Is(e):
		s.renderLoginForm(
			w,
			http.StatusServiceUnavailable,
			constant.DirectoryAwayMessage,
			source,
		)

		return
	case conflict.Is(e):
		s.renderLoginForm(w, http.StatusConflict, e.Error(), source)

		return
	case e != nil:
		s.view.Answer(w, r, s.reporter, e)

		return
	case u == nil:
		s.renderLoginForm(w, http.StatusOK, rejectedMessage(source), source)

		return
	}

	s.completeAuthentication(w, r, session, u)
}
