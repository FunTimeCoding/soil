package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/open_identity_session"
)

func (s *Store) CreateOpenIDConnectSession(
	_ context.Context,
	authorizeCode string,
	q oauth2.Requester,
) error {
	clientIdentifier := q.GetClient().GetID()
	requestIdentifier, scopes, grantedScopes, grantedAudiences, session, form, requestedAt := toRequester(
		q,
	)

	return s.mapper.Create(
		open_identity_session.New(
			authorizeCode,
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
