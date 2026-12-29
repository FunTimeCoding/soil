package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/raid/model/fight"
	"time"
)

func (s *Store) GroupableFights(
	x context.Context,
	since time.Time,
) ([]fight.Fight, error) {
	var result []fight.Fight
	e := groupable(s.mapper.WithContext(x), since).Find(&result).Error

	return result, e
}
