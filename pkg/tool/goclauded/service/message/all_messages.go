package message

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/message"
)

func (s *Service) AllMessages(
	x context.Context,
	limit int,
	skip int,
) ([]message.Message, error) {
	return s.store.AllMessages(x, limit, skip)
}
