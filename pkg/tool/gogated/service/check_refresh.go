package service

import (
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/ory/fosite"
	"github.com/ory/fosite/handler/openid"
	"net/http"
)

func (s *Service) CheckRefresh(
	r *http.Request,
	q fosite.AccessRequester,
) error {
	if !q.GetGrantTypes().ExactOne(constant.GrantRefreshToken) {
		return nil
	}

	session, okay := q.GetSession().(openid.Session)

	if !okay {
		return fosite.ErrServerError.WithHint("unexpected session type")
	}

	u, e := s.AllowedUser(r.Context(), q.GetSession().GetSubject())

	if unavailable.Is(e) {
		return fosite.ErrTemporarilyUnavailable.WithWrap(e)
	}

	if e != nil {
		return fosite.ErrServerError.WithWrap(e)
	}

	signedIn := session.IDTokenClaims().AuthTime

	if u != nil && s.clock().Sub(signedIn) <= constant.AuthenticationAbsoluteTimeToLive {
		return nil
	}

	if f := s.store.RevokeRefreshToken(r.Context(), q.GetID()); f != nil {
		return fosite.ErrServerError.WithWrap(f)
	}

	return fosite.ErrInvalidGrant.WithHint(
		"the sign-in behind this refresh token has ended",
	)
}
