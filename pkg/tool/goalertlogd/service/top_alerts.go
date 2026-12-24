package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/top"
	"github.com/funtimecoding/soil/pkg/time/window"
)

func (s *Service) TopAlerts(
	x context.Context,
	n int,
	w *window.Window,
) ([]top.Record, error) {
	return s.reader.Top(x, n, w)
}
