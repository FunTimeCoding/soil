package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/power_state"
	"gorm.io/gorm/clause"
)

func (s *Store) SavePowerState(x context.Context, v *power_state.PowerState) error {
	return s.mapper.WithContext(x).Clauses(
		clause.OnConflict{
			Columns: []clause.Column{
				{Name: constant.HostKindColumn},
				{Name: constant.HostIdentifierColumn},
			},
			DoUpdates: clause.AssignmentColumns(
				[]string{
					constant.StateColumn,
					constant.StartTimeColumn,
					constant.HostNameColumn,
					constant.ObserveTimeColumn,
				},
			),
		},
	).Create(v).Error
}
