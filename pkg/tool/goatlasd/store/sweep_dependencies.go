package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"time"
)

func (s *Store) SweepDependencies(x context.Context, before time.Time) (int64, error) {
	result := s.mapper.WithContext(x).Where(
		constant.DependencySweepCondition,
		before,
	).Delete(dependency.Stub())

	return result.RowsAffected, result.Error
}
