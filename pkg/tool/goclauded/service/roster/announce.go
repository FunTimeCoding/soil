package roster

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Service) Announce(
	x context.Context,
	sessionIdentifier string,
	name string,
	topic string,
	files string,
) error {
	if e := s.store.Announce(x, name, topic, files); e != nil {
		return e
	}

	y := context.WithoutCancel(x)

	if e := s.store.DeletePendingQueue(
		y,
		sessionIdentifier,
		name,
		constant.QueueTimeout,
	); e != nil {
		return e
	}

	if e := s.store.LogEvent(
		y,
		sessionIdentifier,
		constant.Announce,
		name,
		map[string]string{"topic": topic},
	); e != nil {
		return e
	}

	return s.message.PushQueueBroadcast(
		y,
		constant.QueueSessionAnnounce,
		fmt.Sprintf("%s - %s", name, topic),
	)
}
