package message

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
)

func (s *Service) PushQueueBroadcast(
	x context.Context,
	kind string,
	body string,
) error {
	return s.pushEntryBroadcast(x, queue.NewBroadcast(kind, body))
}
