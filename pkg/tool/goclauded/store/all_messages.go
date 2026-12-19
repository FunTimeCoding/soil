package store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/message"
)

func (s *Store) AllMessages(
	limit int,
	skip int,
) []message.Message {
	var result []message.Message
	errors.PanicOnError(
		s.database.
			Order("create_time DESC").
			Limit(limit).
			Offset(skip).
			Find(&result).Error,
	)

	return result
}
