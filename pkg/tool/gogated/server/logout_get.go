package server

import (
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (s *Server) logoutGet(
	w http.ResponseWriter,
	r *http.Request,
) {
	q := r.URL.Query()
	clientIdentifier := q.Get(webConstant.ClientIdentifierParameter)
	back, e := s.service.PostLogoutLocator(
		clientIdentifier,
		q.Get(webConstant.PostLogoutLocatorParameter),
	)

	if e != nil {
		s.view.Answer(w, r, s.reporter, e)

		return
	}

	row, f := s.authenticatedSession(r)

	if f != nil {
		s.view.Answer(w, r, s.reporter, f)

		return
	}

	if row == nil {
		if back != "" {
			http.Redirect(w, r, back, http.StatusFound)

			return
		}

		s.renderSignedOut(w, "You are already signed out.")

		return
	}

	s.renderLogoutForm(w, "Sign out of every service?", clientIdentifier, back)
}
