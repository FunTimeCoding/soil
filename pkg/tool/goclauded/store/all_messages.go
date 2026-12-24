package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/message"
)

func (s *Store) AllMessages(
	x context.Context,
	limit int,
	skip int,
) ([]message.Message, error) {
	var result []message.Message
	e := s.database.WithContext(x).
		Order("create_time DESC").
		Limit(limit).
		Offset(skip).
		Find(&result).Error

	return result, e
}
