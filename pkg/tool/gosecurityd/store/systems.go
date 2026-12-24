package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/system"
)

func (s *Store) Systems(x context.Context) ([]system.System, error) {
	var result []system.System

	if e := s.database.WithContext(x).Order("name").Find(&result).Error; e != nil {
		return nil, fmt.Errorf("list systems: %w", e)
	}

	return result, nil
}
