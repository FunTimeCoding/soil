package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/watch/digest/event"
	"time"
)

func (s *Service) FlushDrained(
	x context.Context,
	drained map[string][]*event.Event,
) {
	now := time.Now()

	for root, events := range drained {
		s.report(s.flush(x, root, events, now))
	}
}
