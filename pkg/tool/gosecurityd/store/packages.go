package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/installed_package"
)

func (s *Store) Packages(x context.Context, system uint) ([]installed_package.Package, error) {
	var result []installed_package.Package

	if e := s.database.WithContext(x).Where(
		map[string]any{"system_identifier": system},
	).Order("name").Find(&result).Error; e != nil {
		return nil, fmt.Errorf("list packages: %w", e)
	}

	return result, nil
}
