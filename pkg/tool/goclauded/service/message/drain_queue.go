package message

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
)

func (s *Service) DrainQueue(
	x context.Context,
	sessionIdentifier string,
	callsign string,
) ([]queue.Entry, error) {
	return s.store.DrainQueue(x, sessionIdentifier, callsign)
}
