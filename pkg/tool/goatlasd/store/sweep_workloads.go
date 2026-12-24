package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"time"
)

func (s *Store) SweepWorkloads(
	x context.Context,
	source string,
	before time.Time,
) (int64, error) {
	result := s.mapper.WithContext(x).Where(
		constant.SweepCondition,
		source,
		before,
	).Delete(workload.Stub())

	return result.RowsAffected, result.Error
}
