package decision_queue

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store"
	"time"
)

func New(
	s *store.Store,
	n face.EventNotifier,
	clock func() time.Time,
	pulse func(x context.Context, session string, body string) error,
) *Service {
	return &Service{store: s, notifier: n, clock: clock, pulse: pulse}
}
