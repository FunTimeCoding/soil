package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/access_token"
)

func (s *Store) CreateAccessTokenSession(
	_ context.Context,
	signature string,
	q oauth2.Requester,
) error {
	clientIdentifier := q.GetClient().GetID()
	requestIdentifier, scopes, grantedScopes, grantedAudiences, session, form, requestedAt := toRequester(
		q,
	)

	return s.mapper.Create(
		access_token.New(
			signature,
			requestIdentifier,
			clientIdentifier,
			scopes,
			grantedScopes,
			grantedAudiences,
			session,
			form,
			requestedAt,
		),
	).Error
}
