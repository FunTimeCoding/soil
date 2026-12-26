package message

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/domain/delivery_renderer"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
	"time"
)

func (s *Service) DrainImmediateQueue(
	x context.Context,
	sessionIdentifier string,
	callsign string,
) ([]queue.Entry, error) {
	result, e := s.store.DrainImmediateQueue(x, sessionIdentifier, callsign)

	if e != nil {
		return nil, e
	}

	messages, f := s.entryMessages(x, result)

	if f != nil {
		return nil, f
	}

	r := delivery_renderer.New(messages, time.Local)

	for i, v := range result {
		if v.Kind == constant.QueueMessage {
			result[i].Body = r.Cut(v)
		}
	}

	return result, nil
}
