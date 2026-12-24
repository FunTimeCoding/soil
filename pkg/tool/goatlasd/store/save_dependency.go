package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"gorm.io/gorm/clause"
)

func (s *Store) SaveDependency(x context.Context, v *dependency.Dependency) error {
	return s.mapper.WithContext(x).Clauses(
		clause.OnConflict{
			Columns: []clause.Column{
				{Name: constant.JobColumn},
				{Name: constant.PeerColumn},
			},
			DoUpdates: clause.AssignmentColumns(
				[]string{
					constant.TargetColumn,
					constant.RestingColumn,
					constant.HostKindColumn,
					constant.HostIdentifierColumn,
					constant.HostNameColumn,
					constant.ObserveTimeColumn,
				},
			),
		},
	).Create(v).Error
}
