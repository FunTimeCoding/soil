package roster

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Service) Update(
	x context.Context,
	sessionIdentifier string,
	name string,
	topic string,
	message string,
	files string,
) error {
	if e := s.store.UpdateTopic(x, name, topic, files); e != nil {
		return e
	}

	if e := s.store.CreateCompletion(
		x,
		sessionIdentifier,
		name,
		constant.Update,
		topic,
		message,
	); e != nil {
		return e
	}

	if e := s.store.LogEvent(
		x,
		sessionIdentifier,
		constant.Update,
		name,
		map[string]string{"topic": topic, "message": message},
	); e != nil {
		return e
	}

	return s.message.PushQueueBroadcast(
		x,
		constant.QueueSessionUpdate,
		fmt.Sprintf("%s updated scope: %s", name, topic),
	)
}
