package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/open_identity_session"
)

func (s *Store) CreateOpenIDConnectSession(
	x context.Context,
	authorizeCode string,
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
		open_identity_session.New(
			authorizeCode,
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
