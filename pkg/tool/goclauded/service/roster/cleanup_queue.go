package roster

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"time"
)

func (s *Service) cleanupQueue(x context.Context) []error {
	var result []error

	if _, e := s.store.CleanupQueue(x, s.clock().Add(-24*time.Hour)); e != nil {
		result = append(result, e)
	}

	if _, f := s.store.DropAbandonedQueue(
		x,
		s.clock().Add(-constant.AbandonedQueueWindow),
	); f != nil {
		result = append(result, f)
	}

	return result
}
