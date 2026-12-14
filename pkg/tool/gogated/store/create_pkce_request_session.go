package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/proof_key"
)

func (s *Store) CreatePKCERequestSession(
	_ context.Context,
	signature string,
	q oauth2.Requester,
) error {
	clientIdentifier := q.GetClient().GetID()
	requestIdentifier, scopes, grantedScopes, grantedAudiences, session, form, requestedAt := toRequester(
		q,
	)

	return s.mapper.Create(
		proof_key.New(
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
