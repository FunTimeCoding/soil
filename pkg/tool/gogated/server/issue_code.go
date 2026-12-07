package server

import (
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/user"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/token_session"
	"github.com/ory/fosite"
	"github.com/ory/fosite/token/jwt"
	"net/http"
	"time"
)

func (s *Server) issueCode(
	w http.ResponseWriter,
	r *http.Request,
	authorizeRequest fosite.AuthorizeRequester,
	u *user.User,
	authenticationSession string,
	authenticatedAt time.Time,
	requestedAt time.Time,
) {
	for _, scope := range authorizeRequest.GetRequestedScopes() {
		authorizeRequest.GrantScope(scope)
	}

	authorizeResponse, e := s.service.NewAuthorizeResponse(
		r,
		authorizeRequest,
		token_session.New(
			authenticationSession,
			authorizeRequest.GetClient().GetID(),
			&jwt.IDTokenClaims{
				Subject:     u.Identifier,
				AuthTime:    authenticatedAt,
				RequestedAt: requestedAt,
				Extra: u.IdentityClaims(
					authorizeRequest.GetGrantedScopes(),
				),
			},
		),
	)

	if e != nil {
		s.service.WriteAuthorizeError(r, w, authorizeRequest, e)

		return
	}

	s.service.WriteAuthorizeResponse(r, w, authorizeRequest, authorizeResponse)
}
