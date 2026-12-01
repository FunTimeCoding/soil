package event_store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/event_line"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/task_result"
)

func (s *Store) Cleanup() {
	runs := s.mapper.Table(constant.RunsTable).Select(constant.IdentifierColumn)
	errors.PanicOnError(
		s.mapper.
			Table(constant.EventTable).
			Where(constant.RunIdentifierExcluded, runs).
			Delete(event_line.Stub()).Error,
	)
	errors.PanicOnError(
		s.mapper.
			Table(constant.TaskTable).
			Where(constant.RunIdentifierExcluded, runs).
			Delete(task_result.Stub()).Error,
	)
}
