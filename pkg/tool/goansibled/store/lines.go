package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/event_line"
)

func (s *Store) Lines(x context.Context, run uint) ([]*event_line.Line, error) {
	var result []*event_line.Line
	e := s.mapper.WithContext(x).
		Table(constant.EventTable).
		Where(constant.RunIdentifierEquals, run).
		Order(constant.SequenceColumn).
		Find(&result).Error

	return result, e
}
