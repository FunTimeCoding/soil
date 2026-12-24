package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
)

func (s *Store) HostDependencies(
	x context.Context,
	kind string,
	name string,
) ([]*dependency.Dependency, error) {
	var result []*dependency.Dependency

	return result, s.mapper.WithContext(x).Where(
		constant.HostDependencyCondition,
		kind,
		name,
	).Order(constant.DependencyOrder).Find(&result).Error
}
