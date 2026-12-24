package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
	"gorm.io/gorm/clause"
)

func (s *Store) SaveLease(x context.Context, v *lease.Lease) error {
	return s.mapper.WithContext(x).Clauses(
		clause.OnConflict{
			Columns: []clause.Column{
				{Name: constant.SourceColumn},
				{Name: constant.HardwareAddressColumn},
			},
			DoUpdates: clause.AssignmentColumns(
				[]string{
					constant.AddressColumn,
					constant.HostnameColumn,
					constant.ReservedColumn,
					constant.HostKindColumn,
					constant.HostIdentifierColumn,
					constant.HostNameColumn,
					constant.ObserveTimeColumn,
				},
			),
		},
	).Create(v).Error
}
