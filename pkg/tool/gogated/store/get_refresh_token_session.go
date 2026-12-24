package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/refresh_token"
	"gorm.io/gorm"
)

func (s *Store) GetRefreshTokenSession(
	x context.Context,
	signature string,
	i oauth2.Session,
) (oauth2.Requester, error) {
	var row refresh_token.RefreshToken
	e := s.database(x).Where("signature = ?", signature).First(&row).Error

	if e != nil {
		if errors.Is(e, gorm.ErrRecordNotFound) {
			return nil, oauth2.ErrNotFound
		}

		return nil, e
	}

	result, f := fromRequester(
		row.RequestIdentifier,
		row.ClientIdentifier,
		row.Scopes,
		row.GrantedScopes,
		row.GrantedAudiences,
		row.Session,
		row.Form,
		row.RequestTime,
		i,
		func(identifier string) (oauth2.Client, error) {
			return s.getClientInternal(x, identifier)
		},
	)

	if f != nil {
		return nil, f
	}

	if !row.Active {
		return result, oauth2.ErrInactiveToken
	}

	return result, nil
}
