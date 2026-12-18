package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"gorm.io/gorm/clause"
)

func (s *Store) SaveWorkload(p *workload.Workload) error {
	return s.mapper.Clauses(
		clause.OnConflict{
			Columns: []clause.Column{
				{Name: constant.SourceColumn},
				{Name: constant.KindColumn},
				{Name: constant.ScopeColumn},
				{Name: constant.NameColumn},
				{Name: constant.HostKindColumn},
				{Name: constant.HostIdentifierColumn},
			},
			DoUpdates: clause.AssignmentColumns(
				[]string{
					constant.HostNameColumn,
					constant.PackageColumn,
					constant.VersionColumn,
					constant.SeenColumn,
				},
			),
		},
	).Create(p).Error
}
