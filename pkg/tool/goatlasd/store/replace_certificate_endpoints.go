package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/certificate_endpoint"
	"gorm.io/gorm"
)

func (s *Store) ReplaceCertificateEndpoints(
	x context.Context,
	source string,
	v []*certificate_endpoint.Endpoint,
) error {
	return relational.WriteSerializable(
		s.mapper.WithContext(x),
		func(d *gorm.DB) error {
			e := d.Where(constant.SourceCondition, source).Delete(
				certificate_endpoint.Stub(),
			).Error

			if e != nil || len(v) == 0 {
				return e
			}

			return d.Create(v).Error
		},
	)
}
