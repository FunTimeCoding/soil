package event_store

import (
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/event_line"
)

func (s *Store) Lines(run uint) ([]*event_line.Line, error) {
	var result []*event_line.Line
	e := s.mapper.
		Table(constant.EventTable).
		Where(constant.RunIdentifierEquals, run).
		Order(constant.SequenceColumn).
		Find(&result).Error

	return result, e
}
