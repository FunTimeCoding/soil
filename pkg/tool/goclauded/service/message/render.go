package message

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/domain/delivery_renderer"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
	"time"
)

func (s *Service) Render(x context.Context, entries []queue.Entry) (string, error) {
	messages, e := s.entryMessages(x, entries)

	if e != nil {
		return "", e
	}

	return delivery_renderer.New(messages, time.Local).Context(entries), nil
}
