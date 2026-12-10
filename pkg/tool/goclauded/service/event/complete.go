package event

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Service) Complete(
	x context.Context,
	sessionIdentifier string,
	name string,
	topic string,
	message string,
) error {
	c, e := s.store.UpsertCompletion(
		sessionIdentifier,
		name,
		constant.Complete,
		topic,
		message,
	)

	if e != nil {
		return e
	}

	if f := s.store.UpsertEvent(
		sessionIdentifier,
		constant.Complete,
		name,
		map[string]string{constant.Topic: topic, constant.Message: message},
	); f != nil {
		return f
	}

	if g := s.message.PushQueueBroadcast(
		constant.QueueSessionComplete,
		fmt.Sprintf("%s completed %s", name, topic),
	); g != nil {
		return g
	}

	slug, metadata, f := s.document.SessionMetadata(sessionIdentifier)

	if f != nil {
		return f
	}

	if slug == "" {
		return nil
	}

	s.report(
		s.document.PushCompletion(
			context.WithoutCancel(x),
			slug,
			c,
			message,
			metadata,
		),
	)

	return nil
}
