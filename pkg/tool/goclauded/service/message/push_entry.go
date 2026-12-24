package message

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
)

func (s *Service) pushEntry(x context.Context, e *queue.Entry) error {
	if f := s.store.PushEntry(x, e); f != nil {
		return f
	}

	s.notify()

	return nil
}
