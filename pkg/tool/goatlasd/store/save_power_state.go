package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/power_state"
	"gorm.io/gorm/clause"
)

func (s *Store) SavePowerState(v *power_state.PowerState) error {
	return s.mapper.Clauses(
		clause.OnConflict{
			Columns: []clause.Column{
				{Name: constant.HostKindColumn},
				{Name: constant.HostIdentifierColumn},
			},
			DoUpdates: clause.AssignmentColumns(
				[]string{
					constant.StateColumn,
					constant.StateStartColumn,
					constant.HostNameColumn,
					constant.SeenColumn,
				},
			),
		},
	).Create(v).Error
}
