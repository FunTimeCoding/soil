package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"gorm.io/gorm/clause"
)

func (s *Store) SaveDependency(v *dependency.Dependency) error {
	return s.mapper.Clauses(
		clause.OnConflict{
			Columns: []clause.Column{
				{Name: constant.JobColumn},
				{Name: constant.PeerColumn},
			},
			DoUpdates: clause.AssignmentColumns(
				[]string{
					constant.HostColumn,
					constant.RestingColumn,
					constant.PlaceKindColumn,
					constant.PlaceIdentifierColumn,
					constant.PlaceNameColumn,
					constant.SeenColumn,
				},
			),
		},
	).Create(v).Error
}
