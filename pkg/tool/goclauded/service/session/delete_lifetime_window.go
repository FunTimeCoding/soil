package session

import (
	"context"
	"github.com/funtimecoding/soil/pkg/time/window"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/deletion_result"
)

func (s *Service) deleteLifetimeWindow(
	x context.Context,
	r *session.Session,
	result *deletion_result.Result,
) error {
	if r.Callsign == nil || *r.Callsign == "" {
		return nil
	}

	lifetime := window.Whole().WithStart(r.StartTime)
	queued, e := s.store.DeleteQueueWindow(x, *r.Callsign, lifetime)

	if e != nil {
		return e
	}

	result.Queue = queued
	notified, f := s.store.DeleteNotificationWindow(x, *r.Callsign, lifetime)

	if f != nil {
		return f
	}

	result.Notifications = notified

	return nil
}
