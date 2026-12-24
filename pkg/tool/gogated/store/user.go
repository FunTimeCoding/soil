package store

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gogated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/user"
	"github.com/funtimecoding/soil/pkg/tool/gogated/types/user_query"
	"gorm.io/gorm"
)

func (s *Store) User(x context.Context, q *user_query.Query) (*user.User, error) {
	var condition string
	var value string
	c := q.Criteria()

	switch c.Criterion {
	case constant.UserIdentifierCriterion:
		condition, value = "identifier = ?", c.Identifier
	case constant.UserMailCriterion:
		condition, value = "mail = ?", c.Mail
	case constant.UserDirectoryCriterion:
		condition, value = "directory_identifier = ?", c.Directory
	default:
		return nil, validation.New(constant.UserQueryUnset)
	}

	var row user.User
	e := s.database(x).Where(condition, value).First(&row).Error

	if e != nil {
		if errors.Is(e, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, e
	}

	return &row, nil
}
