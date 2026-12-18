package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
)

func (s *Store) HostDependencies(
	kind string,
	name string,
) ([]*dependency.Dependency, error) {
	var result []*dependency.Dependency

	return result, s.mapper.Where(
		constant.HostDependencyCondition,
		kind,
		name,
	).Order(constant.DependencyOrder).Find(&result).Error
}
