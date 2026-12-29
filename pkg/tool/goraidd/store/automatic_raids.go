package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
	"time"
)

func (s *Store) AutomaticRaids(
	x context.Context,
	since time.Time,
) ([]raid.Raid, error) {
	var result []raid.Raid
	e := s.mapper.WithContext(x).
		Where("automatic AND date >= ?", since).
		Order("date ASC").
		Find(&result).Error

	return result, e
}
