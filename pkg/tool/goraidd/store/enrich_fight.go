package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/raid/model/fight"
	"github.com/funtimecoding/soil/pkg/raid/model/player_fight_statistic"
	"github.com/funtimecoding/soil/pkg/relational"
	"gorm.io/gorm"
)

func (s *Store) EnrichFight(
	x context.Context,
	filename string,
	columns map[string]any,
	statistics []*player_fight_statistic.Statistic,
) error {
	return relational.WriteSerializable(
		s.mapper.WithContext(x),
		func(y *gorm.DB) error {
			if e := y.Model(fight.Stub()).Where("filename = ?", filename).
				Updates(columns).Error; e != nil {
				return e
			}

			if e := y.Where("filename = ?", filename).
				Delete(player_fight_statistic.Stub()).Error; e != nil {
				return e
			}

			for _, v := range statistics {
				v.Filename = filename

				if e := y.Create(v).Error; e != nil {
					return e
				}
			}

			return nil
		},
	)
}
