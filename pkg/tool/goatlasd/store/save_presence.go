package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/presence"
	"gorm.io/gorm/clause"
)

func (s *Store) SavePresence(v *presence.Presence) error {
	return s.mapper.Clauses(
		clause.OnConflict{
			Columns: []clause.Column{
				{Name: constant.PlaceKindColumn},
				{Name: constant.PlaceIdentifierColumn},
			},
			DoUpdates: clause.AssignmentColumns(
				[]string{
					constant.StateColumn,
					constant.StateStartColumn,
					constant.PlaceNameColumn,
					constant.SeenColumn,
				},
			),
		},
	).Create(v).Error
}
