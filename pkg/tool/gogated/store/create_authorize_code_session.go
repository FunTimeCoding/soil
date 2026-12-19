package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/authorization_code"
)

func (s *Store) CreateAuthorizeCodeSession(
	_ context.Context,
	code string,
	q oauth2.Requester,
) error {
	clientIdentifier := q.GetClient().GetID()
	requestIdentifier, scopes, grantedScopes, grantedAudiences, session, form, requestTime := toRequester(
		q,
	)

	return s.mapper.Create(
		authorization_code.New(
			code,
			requestIdentifier,
			clientIdentifier,
			scopes,
			grantedScopes,
			grantedAudiences,
			session,
			form,
			requestTime,
		),
	).Error
}
