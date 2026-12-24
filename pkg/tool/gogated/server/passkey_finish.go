package server

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"net/http"
)

func (s *Server) passkeyFinish(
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
	u, e := s.service.FinishPasskeyAuthentication(
		r.Context(),
		cookie.Value,
		[]byte(r.FormValue(constant.PasskeyCredentialField)),
	)
	source := s.defaultSource()

	switch {
	case unavailable.Is(e):
		s.renderLoginForm(
			w,
			http.StatusServiceUnavailable,
			constant.DirectoryAwayMessage,
			source,
		)

		return
	case e != nil:
		s.view.Answer(w, r, s.reporter, e)

		return
	case u == nil:
		s.renderLoginForm(
			w,
			http.StatusOK,
			constant.PasskeyRejectedMessage,
			source,
		)

		return
	}

	s.completeAuthentication(w, r, session, u)
}
