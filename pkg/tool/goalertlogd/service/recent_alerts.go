package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/time/window"
)

func (s *Service) RecentAlerts(x context.Context, w *window.Window) ([]record.Record, error) {
	return s.reader.Recent(x, w)
}
