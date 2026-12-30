package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/authority_request"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
	"gorm.io/gorm"
	"time"
)

func (s *Store) CompleteAuthorityRequest(
	x context.Context,
	q authority_request.Request,
	r record.Record,
	moment time.Time,
) error {
	return relational.WriteSerializable(
		s.database.WithContext(x),
		func(d *gorm.DB) error {
			closed := d.Where("identifier = ?", q.Identifier).
				Delete(authority_request.Stub())

			if closed.Error != nil {
				return closed.Error
			}

			if closed.RowsAffected == 0 {
				return conflict.Format(constant.RequestGone, q.Name)
			}

			if e := d.Model(record.Stub()).
				Where("name = ? AND revoked_at IS NULL", q.Name).
				Update("revoked_at", moment).Error; e != nil {
				return e
			}

			return d.Create(&r).Error
		},
	)
}
