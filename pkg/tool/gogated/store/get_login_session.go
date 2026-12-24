package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/login_session"
	"gorm.io/gorm"
	"time"
)

func (s *Store) GetLoginSession(
	x context.Context,
	identifier string,
) (*login_session.LoginSession, error) {
	var row login_session.LoginSession
	e := s.database(x).Where("identifier = ?", identifier).First(&row).Error

	if e != nil {
		if errors.Is(e, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, e
	}

	if time.Since(row.CreateTime) > constant.LoginSessionLifetime {
		return nil, s.DeleteLoginSession(x, identifier)
	}

	return &row, nil
}
