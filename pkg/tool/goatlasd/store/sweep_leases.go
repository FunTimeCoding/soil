package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
	"time"
)

func (s *Store) SweepLeases(
	source string,
	before time.Time,
) (int64, error) {
	result := s.mapper.Where(
		constant.SweepCondition,
		source,
		before,
	).Delete(lease.Stub())

	return result.RowsAffected, result.Error
}
