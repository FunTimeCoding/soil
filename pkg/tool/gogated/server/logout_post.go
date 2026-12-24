package server

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
)

func (s *Server) logoutPost(
	w http.ResponseWriter,
	r *http.Request,
) {
	cookie, e := r.Cookie(constant.AuthenticationCookieName)

	if e == nil {
		errors.Panic(
			s.service.DeleteAuthenticationSession(r.Context(), cookie.Value),
		)
	}

	http.SetCookie(
		w,
		&http.Cookie{
			Name:   constant.AuthenticationCookieName,
			MaxAge: -1,
			Path:   "/",
		},
	)
	back, f := s.service.PostLogoutLocator(
		r.Context(),
		r.FormValue(webConstant.ClientIdentifierParameter),
		r.FormValue(webConstant.PostLogoutLocatorParameter),
	)
	errors.Panic(f)

	if back != "" {
		http.Redirect(w, r, back, http.StatusSeeOther)

		return
	}

	s.renderLogout(w, "You are logged out.")
}
