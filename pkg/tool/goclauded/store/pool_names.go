package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/pool_name"
)

func (s *Store) poolNames(x context.Context) ([]string, error) {
	var entries []pool_name.PoolName

	if e := s.database.WithContext(x).Order(constant.Identifier).Find(&entries).Error; e != nil {
		return nil, e
	}

	if len(entries) == 0 {
		return constant.DefaultNames, nil
	}

	result := make([]string, len(entries))

	for i, e := range entries {
		result[i] = e.Name
	}

	return result, nil
}
