package event_store

import (
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/event_line"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/task_result"
	"gorm.io/gorm"
)

func (s *Store) Append(
	l *event_line.Line,
	rows []*task_result.Result,
) error {
	return s.mapper.Transaction(
		func(x *gorm.DB) error {
			if e := x.Table(constant.EventTable).Create(l).Error; e != nil {
				return e
			}

			if len(rows) == 0 {
				return nil
			}

			for _, r := range rows {
				r.RunIdentifier = l.RunIdentifier
			}

			return x.Table(constant.TaskTable).Create(rows).Error
		},
	)
}
