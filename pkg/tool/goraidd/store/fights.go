package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/raid/model/fight"
)

func (s *Store) Fights(x context.Context) ([]fight.Fight, error) {
	var fights []fight.Fight
	e := s.mapper.WithContext(x).Order("timestamp desc").Find(&fights).Error

	return fights, e
}
