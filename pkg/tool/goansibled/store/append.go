package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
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
	return relational.WriteSerializable(
		s.mapper.WithContext(x),
		func(t *gorm.DB) error {
			line := *l

			if e := t.Table(constant.EventTable).Create(&line).Error; e != nil {
				return e
			}

			if len(rows) == 0 {
				return nil
			}

			stored := make([]*task_result.Result, 0, len(rows))

			for _, r := range rows {
				c := *r
				c.RunIdentifier = line.RunIdentifier
				stored = append(stored, &c)
			}

			return t.Table(constant.TaskTable).Create(stored).Error
		},
	)
}
