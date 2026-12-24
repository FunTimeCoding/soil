package message

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
)

func (s *Service) PushQueue(
	x context.Context,
	sessionIdentifier string,
	callsign string,
	kind string,
	body string,
) error {
	return s.pushEntry(x, queue.New(sessionIdentifier, callsign, kind, body))
}
