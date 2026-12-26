package store

import (
	"authelia.com/provider/oauth2"
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/authorization_code"
	"gorm.io/gorm"
)

func (s *Store) GetAuthorizeCodeSession(
	x context.Context,
	code string,
	i oauth2.Session,
) (oauth2.Requester, error) {
	var row authorization_code.AuthorizationCode
	e := s.database(x).Where("signature = ?", code).First(&row).Error

	if e != nil {
		if errors.Is(e, gorm.ErrRecordNotFound) {
			return nil, oauth2.ErrNotFound
		}

		return nil, e
	}

	r, e := row.Requester(
		i,
		func(identifier string) (oauth2.Client, error) {
			return s.getClientInternal(x, identifier)
		},
	)

	if e != nil {
		return nil, e
	}

	if !row.Active {
		return r, oauth2.ErrInvalidatedAuthorizeCode
	}

	return r, nil
}
