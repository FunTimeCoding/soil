package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/store/record"
	"strings"
	"time"
)

func (s *Store) PlayerAttendance(x context.Context, since time.Time) ([]record.Attendance, error) {
	var available int64

	if e := s.mapper.WithContext(x).Model(raid.Stub()).
		Where("date >= ? AND NOT running", since).
		Count(&available).Error; e != nil {
		return nil, e
	}
	var rows []record.Attendance

	if e := s.attendedFights(x, since).
		Select(
			constant.AccountColumn,
			"count(DISTINCT fights.raid_id) as fights",
		).
		Group(constant.AccountColumn).
		Order("fights DESC, account ASC").
		Find(&rows).Error; e != nil {
		return nil, e
	}
	var characters []record.Character

	if e := s.attendedFights(x, since).
		Distinct(constant.AccountColumn, "player_fight_statistics.name").
		Order("player_fight_statistics.name ASC").
		Find(&characters).Error; e != nil {
		return nil, e
	}
	names := map[string][]string{}

	for _, c := range characters {
		names[c.Account] = append(names[c.Account], c.Name)
	}

	for i, r := range rows {
		rows[i].Characters = strings.Join(names[r.Account], ", ")
		rows[i].Available = int(available)
	}

	return rows, nil
}
