package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/access_token"
)

func (s *Store) CreateAccessTokenSession(
	x context.Context,
	signature string,
	q oauth2.Requester,
) error {
	clientIdentifier := q.GetClient().GetID()
	requestIdentifier, scopes, grantedScopes, grantedAudiences, session, form, requestTime, e := requesterColumns(
		q,
	)

	if e != nil {
		return e
	}

	return s.database(x).Create(
		access_token.New(
			signature,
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
