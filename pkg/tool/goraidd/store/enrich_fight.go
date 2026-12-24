package store

import (
	"context"
	gw2Constant "github.com/funtimecoding/soil/pkg/gw2/constant"
	"github.com/funtimecoding/soil/pkg/raid/model/fight"
	"github.com/funtimecoding/soil/pkg/raid/model/player_fight_statistic"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"gorm.io/gorm"
	"strings"
)

func (s *Store) EnrichFight(
	x context.Context,
	name string,
	columns map[string]any,
	statistics []*player_fight_statistic.Statistic,
) (bool, error) {
	base := strings.TrimSuffix(name, gw2Constant.DetailedWvWKillSuffix)
	result := false
	e := relational.WriteSerializable(
		s.mapper.WithContext(x),
		func(y *gorm.DB) error {
			var f fight.Fight
			found, e := relational.FindOne(
				y.Where("filename LIKE ?", join.Empty("%", base, "%")),
				&f,
			)

			if e != nil || !found || f.Enriched {
				return e
			}

			if g := y.Model(&f).Updates(columns).Error; g != nil {
				return g
			}

			if g := y.Where("filename = ?", f.Filename).
				Delete(player_fight_statistic.Stub()).Error; g != nil {
				return g
			}

			for _, v := range statistics {
				v.Filename = f.Filename

				if g := y.Create(v).Error; g != nil {
					return g
				}
			}

			result = true

			return nil
		},
	)

	return result, e
}
