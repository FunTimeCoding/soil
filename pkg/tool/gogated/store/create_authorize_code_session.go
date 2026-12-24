package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/authorization_code"
)

func (s *Store) CreateAuthorizeCodeSession(
	x context.Context,
	code string,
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
