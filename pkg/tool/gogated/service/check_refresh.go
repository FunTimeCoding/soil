package service

import (
	"authelia.com/provider/oauth2"
	"authelia.com/provider/oauth2/handler/openid"
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"net/http"
)

func (s *Service) CheckRefresh(
	x context.Context,
	r *http.Request,
	q oauth2.AccessRequester,
) error {
	if !q.GetGrantTypes().ExactOne(constant.GrantRefreshToken) {
		return nil
	}

	session, okay := q.GetSession().(openid.Session)

	if !okay {
		return oauth2.ErrServerError.WithHint("unexpected session type")
	}

	u, e := s.AllowedUser(r.Context(), q.GetSession().GetSubject())

	if unavailable.Is(e) {
		return oauth2.ErrTemporarilyUnavailable.WithWrap(e)
	}

	if e != nil {
		return oauth2.ErrServerError.WithWrap(e)
	}

	authenticationTime := session.IDTokenClaims().GetAuthTimeSafe()

	if u != nil && s.clock().Sub(authenticationTime) <= constant.AuthenticationAbsoluteLifetime {
		return nil
	}

	if f := s.store.RevokeRefreshToken(r.Context(), q.GetID()); f != nil {
		return oauth2.ErrServerError.WithWrap(f)
	}

	return oauth2.ErrInvalidGrant.WithHint(
		"the authentication behind this refresh token has ended",
	)
}
