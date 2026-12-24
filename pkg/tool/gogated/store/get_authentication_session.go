package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/authentication_session"
	"gorm.io/gorm"
	"time"
)

func (s *Store) GetAuthenticationSession(
	x context.Context,
	identifier string,
) (*authentication_session.AuthenticationSession, error) {
	var row authentication_session.AuthenticationSession
	e := s.database(x).Where("identifier = ?", identifier).First(&row).Error

	if e != nil {
		if errors.Is(e, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, e
	}

	now := time.Now()
	idle := now.Sub(row.LastUseTime) > constant.AuthenticationIdleLifetime
	absolute := now.Sub(row.CreateTime) >
		constant.AuthenticationAbsoluteLifetime

	if idle || absolute {
		return nil, s.DeleteAuthenticationSession(x, identifier)
	}

	row.LastUseTime = now
	e = s.database(x).Model(authentication_session.Stub()).
		Where("identifier = ?", identifier).
		Update(constant.LastUseTimeColumn, now).Error

	if e != nil {
		return nil, e
	}

	return &row, nil
}
