package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/raid/model/fight"
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/types/raid_plan"
	"gorm.io/gorm"
)

func (s *Store) ApplyRaidPlan(
	x context.Context,
	p *raid_plan.Plan,
) error {
	return relational.WriteSerializable(
		s.mapper.WithContext(x),
		func(y *gorm.DB) error {
			for _, c := range p.Changes {
				if e := applyRaidChange(y, c); e != nil {
					return e
				}
			}

			if len(p.Dropped) == 0 {
				return nil
			}

			if e := y.Model(fight.Stub()).
				Where("raid_id IN ?", p.Dropped).
				Update("raid_id", nil).Error; e != nil {
				return e
			}

			return y.Where("id IN ? AND automatic", p.Dropped).
				Delete(raid.Stub()).Error
		},
	)
}
