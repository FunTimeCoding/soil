package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/time/window"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/notification"
)

func (s *Store) DeleteNotificationWindow(
	x context.Context,
	callsign string,
	w *window.Window,
) (int64, error) {
	d := s.database.WithContext(x).Where("callsign = ?", callsign)

	if start, started := w.Start(); started {
		d = d.Where("create_time >= ?", start)
	}

	if end, ended := w.End(); ended {
		d = d.Where("create_time < ?", end)
	}

	result := d.Delete(notification.Stub())

	return result.RowsAffected, result.Error
}
