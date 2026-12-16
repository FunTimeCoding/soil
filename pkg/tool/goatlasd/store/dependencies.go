package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
)

func (s *Store) Dependencies() ([]*dependency.Dependency, error) {
	var result []*dependency.Dependency

	return result, s.mapper.Order(constant.DependencyOrder).Find(&result).Error
}
