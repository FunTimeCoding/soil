package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/authority_request"
	"gorm.io/gorm"
)

func (s *Store) CreateAuthorityRequest(
	x context.Context,
	r authority_request.Request,
) error {
	return relational.WriteSerializable(
		s.database.WithContext(x),
		func(d *gorm.DB) error {
			open, e := relational.FindOne(
				d.Where("name = ?", r.Name),
				authority_request.Stub(),
			)

			if e != nil {
				return e
			}

			if open {
				return conflict.Format(constant.RequestOpen, r.Name)
			}

			return d.Create(&r).Error
		},
	)
}
