package service

import (
	"authelia.com/provider/oauth2"
	"context"
	"github.com/funtimecoding/soil/pkg/errors/forbidden"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/token_session"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/user_query"
)

func (s *Service) UserDetail(
	x context.Context,
	token string,
) (map[string]any, error) {
	_, q, e := s.provider.IntrospectToken(
		x,
		token,
		oauth2.AccessToken,
		token_session.Stub(),
	)

	if e != nil {
		return nil, e
	}

	granted := q.GetGrantedScopes()

	if !granted.Has(constant.ScopeOpenIdentity) {
		return nil, forbidden.Format(
			"the token was not granted %s",
			constant.ScopeOpenIdentity,
		)
	}

	subject := q.GetSession().GetSubject()
	u, f := s.store.User(x, user_query.New().Identifier(subject))

	if f != nil {
		return nil, f
	}

	if u == nil {
		return nil, oauth2.ErrRequestUnauthorized.WithHint(
			"No user holds this token.",
		)
	}

	result := u.IdentityClaims(granted)
	result[constant.ClaimSubject] = subject

	return result, nil
}
