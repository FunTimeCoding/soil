package message

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
)

func (s *Service) QueuedCounts(
	x context.Context,
	sessions []session.Session,
) (map[string]int64, error) {
	return s.store.QueuedCounts(x, sessions)
}
