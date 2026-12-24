package message

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
)

func (s *Service) pushEntryBroadcast(x context.Context, template *queue.Entry) error {
	sessions, e := s.store.ListSessions(x)

	if e != nil {
		return e
	}

	if f := s.store.PushQueueBroadcast(x, sessions, template); f != nil {
		return f
	}

	s.notify()

	return nil
}
