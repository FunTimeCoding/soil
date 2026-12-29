package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/raid/model/player_fight_statistic"
	"gorm.io/gorm"
	"time"
)

func (s *Store) attendedFights(
	x context.Context,
	since time.Time,
) *gorm.DB {
	return s.mapper.WithContext(x).Model(player_fight_statistic.Stub()).
		Joins(
			"JOIN fights ON fights.filename = player_fight_statistics.filename",
		).
		Joins("JOIN raids ON raids.id = fights.raid_id AND NOT raids.running").
		Where("fights.timestamp >= ?", since)
}
