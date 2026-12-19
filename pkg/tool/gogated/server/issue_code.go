package server

import (
	"authelia.com/provider/oauth2"
	"authelia.com/provider/oauth2/token/jwt"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/user"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/token_session"
	"net/http"
	"time"
)

func (s *Server) issueCode(
	w http.ResponseWriter,
	r *http.Request,
	authorizeRequest oauth2.AuthorizeRequester,
	u *user.User,
	authenticationSession string,
	authenticationTime time.Time,
	requestTime time.Time,
) {
	for _, scope := range authorizeRequest.GetRequestedScopes() {
		authorizeRequest.GrantScope(scope)
	}

	for _, audience := range authorizeRequest.GetClient().GetAudience() {
		authorizeRequest.GrantAudience(audience)
	}

	authorizeResponse, e := s.service.NewAuthorizeResponse(
		r,
		authorizeRequest,
		token_session.New(
			authenticationSession,
			&jwt.IDTokenClaims{
				Subject:  u.Identifier,
				AuthTime: jwt.NewNumericDate(authenticationTime),
				Extra:    u.IdentityClaims(authorizeRequest.GetGrantedScopes()),
			},
			requestTime,
		),
	)

	if e != nil {
		s.service.WriteAuthorizeError(r, w, authorizeRequest, e)

		return
	}

	s.service.WriteAuthorizeResponse(r, w, authorizeRequest, authorizeResponse)
}
