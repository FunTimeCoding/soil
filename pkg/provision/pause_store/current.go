package pause_store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/model/pause"
)

func (s *Store) Current(x context.Context) (*pause.Pause, error) {
	var result []pause.Pause

	if e := s.mapper.WithContext(x).Table(s.tableName).
		Order(constant.NewestPauseOrder).
		Limit(1).
		Find(&result).Error; e != nil {
		return nil, e
	}

	if len(result) == 0 {
		return nil, nil
	}

	return &result[0], nil
}
