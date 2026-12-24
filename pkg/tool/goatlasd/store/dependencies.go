package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
)

func (s *Store) Dependencies(x context.Context) ([]*dependency.Dependency, error) {
	var result []*dependency.Dependency

	return result, s.mapper.WithContext(x).Order(constant.DependencyOrder).Find(
		&result,
	).Error
}
