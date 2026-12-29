package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/store/record"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/types/squad_fight"
	"time"
)

func (s *Store) SquadFights(
	x context.Context,
	since time.Time,
) ([]*squad_fight.Fight, error) {
	var rows []record.SquadMember
	e := groupable(s.mapper.WithContext(x), since).
		Table("fights").
		Select(
			"fights.filename",
			"fights.timestamp",
			"fights.duration_ms",
			"player_fight_statistics.account",
			"player_fight_statistics.name",
			"player_fight_statistics.commander",
		).
		Joins(
			"JOIN player_fight_statistics ON player_fight_statistics.filename = fights.filename",
		).
		Order("fights.filename ASC").
		Find(&rows).Error

	if e != nil {
		return nil, e
	}

	var result []*squad_fight.Fight

	for _, r := range rows {
		if len(result) == 0 || result[len(result)-1].Filename != r.Filename {
			result = append(
				result,
				squad_fight.New(
					r.Filename,
					r.Timestamp,
					time.Duration(r.DurationMS)*time.Millisecond,
				),
			)
		}

		result[len(result)-1].Add(r.Account, r.Name, r.Commander)
	}

	return result, nil
}
