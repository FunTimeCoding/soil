package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/event_line"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/task_result"
)

func (s *Store) Cleanup(x context.Context) error {
	d := s.mapper.WithContext(x)
	runs := d.Table(constant.RunsTable).Select(constant.IdentifierColumn)

	if e := d.Table(constant.EventTable).
		Where(constant.RunIdentifierExcluded, runs).
		Delete(event_line.Stub()).Error; e != nil {
		return e
	}

	return d.Table(constant.TaskTable).
		Where(constant.RunIdentifierExcluded, runs).
		Delete(task_result.Stub()).Error
}
