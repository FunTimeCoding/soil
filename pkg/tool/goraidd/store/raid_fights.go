package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/raid/model/fight"
)

func (s *Store) RaidFights(x context.Context, raidIdentifier int) ([]fight.Fight, error) {
	var fights []fight.Fight
	e := s.mapper.WithContext(x).
		Where("raid_id = ?", raidIdentifier).
		Order("timestamp ASC").
		Find(&fights).Error

	return fights, e
}
