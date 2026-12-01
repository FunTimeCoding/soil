package event_store

import (
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/task_result"
)

func (s *Store) Tasks(run uint) ([]*task_result.Result, error) {
	var result []*task_result.Result
	e := s.mapper.
		Table(constant.TaskTable).
		Where(constant.RunIdentifierEquals, run).
		Order(constant.IdentifierColumn).
		Find(&result).Error

	return result, e
}
