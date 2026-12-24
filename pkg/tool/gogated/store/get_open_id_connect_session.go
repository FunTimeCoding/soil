package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/open_identity_session"
	"gorm.io/gorm"
)

func (s *Store) GetOpenIDConnectSession(
	x context.Context,
	authorizeCode string,
	q oauth2.Requester,
) (oauth2.Requester, error) {
	var row open_identity_session.Session
	e := s.database(x).Where("signature = ?", authorizeCode).First(&row).Error

	if e != nil {
		if errors.Is(e, gorm.ErrRecordNotFound) {
			return nil, oauth2.ErrNotFound
		}

		return nil, e
	}

	return fromRequester(
		row.RequestIdentifier,
		row.ClientIdentifier,
		row.Scopes,
		row.GrantedScopes,
		row.GrantedAudiences,
		row.Session,
		row.Form,
		row.RequestTime,
		q.GetSession(),
		func(identifier string) (oauth2.Client, error) {
			return s.getClientInternal(x, identifier)
		},
	)
}
