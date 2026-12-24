package server

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/login_session"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/user"
	"github.com/funtimecoding/soil/pkg/web"
	"net/http"
	"net/url"
	"time"
)

func (s *Server) completeAuthentication(
	w http.ResponseWriter,
	r *http.Request,
	session *login_session.LoginSession,
	u *user.User,
) {
	originalQuery, f := url.ParseQuery(session.AuthorizeRequest)
	errors.Panic(f)
	originalRequest := &http.Request{
		Method: http.MethodGet,
		URL:    &url.URL{RawQuery: originalQuery.Encode()},
		Form:   originalQuery,
	}
	authorizeRequest, e := s.service.NewAuthorizeRequest(originalRequest)

	if e != nil {
		s.service.WriteAuthorizeError(r, w, authorizeRequest, e)

		return
	}

	authenticationTime := time.Now()
	authenticationIdentifier, e := s.service.CreateAuthenticationSession(
		r.Context(),
		u.Identifier,
		r.UserAgent(),
		web.ClientAddress(r),
		authenticationTime,
	)

	if e != nil {
		s.view.Answer(w, r, s.reporter, e)

		return
	}

	errors.Panic(s.service.DeleteLoginSession(r.Context(), session.Identifier))
	http.SetCookie(
		w,
		&http.Cookie{
			Name:   constant.CookieName,
			MaxAge: -1,
			Path:   "/authorize",
		},
	)
	setAuthenticationCookie(w, authenticationIdentifier)
	s.issueCode(
		w,
		r,
		authorizeRequest,
		u,
		authenticationIdentifier,
		authenticationTime,
		session.CreateTime,
	)
}
