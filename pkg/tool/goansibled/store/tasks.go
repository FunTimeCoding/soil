package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/task_result"
)

func (s *Store) Tasks(x context.Context, run uint) ([]*task_result.Result, error) {
	var result []*task_result.Result
	e := s.mapper.WithContext(x).
		Table(constant.TaskTable).
		Where(constant.RunIdentifierEquals, run).
		Order(constant.IdentifierColumn).
		Find(&result).Error

	return result, e
}
