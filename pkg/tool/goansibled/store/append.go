package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/event_line"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/task_result"
	"gorm.io/gorm"
)

func (s *Store) Append(
	x context.Context,
	l *event_line.Line,
	rows []*task_result.Result,
) error {
	return s.mapper.WithContext(x).Transaction(
		func(t *gorm.DB) error {
			if e := t.Table(constant.EventTable).Create(l).Error; e != nil {
				return e
			}

			if len(rows) == 0 {
				return nil
			}

			for _, r := range rows {
				r.RunIdentifier = l.RunIdentifier
			}

			return t.Table(constant.TaskTable).Create(rows).Error
		},
	)
}
