package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/raid/model/player_fight_statistic"
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/store/record"
	"time"
)

func (s *Store) PlayerAttendance(x context.Context, since time.Time) ([]record.Attendance, error) {
	var available int64

	if e := s.mapper.WithContext(x).Model(raid.Stub()).
		Where("date >= ?", since).
		Count(&available).Error; e != nil {
		return nil, e
	}
	var rows []record.Attendance

	if e := s.mapper.WithContext(x).Model(player_fight_statistic.Stub()).
		Select(
			constant.AccountColumn,
			"string_agg(DISTINCT name, ', ' ORDER BY name) as characters",
			"count(DISTINCT fights.raid_id) as fights",
		).
		Joins(
			"JOIN fights ON fights.filename = player_fight_statistics.filename",
		).
		Where("fights.raid_id IS NOT NULL").
		Where("fights.timestamp >= ?", since).
		Group(constant.AccountColumn).
		Order("fights DESC").
		Find(&rows).Error; e != nil {
		return nil, e
	}

	for i := range rows {
		rows[i].Available = int(available)
	}

	return rows, nil
}
