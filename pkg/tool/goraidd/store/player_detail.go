package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/store/record"
)

func (s *Store) PlayerDetail(x context.Context, account string) ([]record.PlayerRaid, error) {
	var rows []record.PlayerRaid
	e := s.mapper.WithContext(x).
		Table("player_fight_statistics").
		Select(
			"raids.id as raid_id",
			"raids.name as raid_name",
			"raids.date as raid_date",
			`(SELECT count(*) FROM fights f2
				  WHERE f2.raid_id = raids.id) as raid_fights`,
			"profession",
			"count(*) as fights",
			"sum(damage) as damage",
			"sum(healing) as healing",
			"sum(condition_cleanses) as condition_cleanses",
			"sum(boon_strips) as boon_strips",
			"sum(barrier) as barrier",
			"sum(downs) as downs",
			"sum(dead_count) as dead_count",
			"sum(active_time_ms) as active_time_ms",
			"avg(commander_distance) as commander_distance",
		).
		Joins(
			"JOIN fights ON fights.filename = player_fight_statistics.filename",
		).
		Joins("JOIN raids ON raids.id = fights.raid_id").
		Where("player_fight_statistics.account = ?", account).
		Group("raids.id, raids.name, raids.date, profession").
		Order("raids.date DESC, sum(damage) DESC").
		Find(&rows).Error

	return rows, e
}
