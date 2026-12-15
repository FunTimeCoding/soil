package service

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/top"
	"github.com/funtimecoding/soil/pkg/time/window"
)

func (s *Service) TopAlerts(
	n int,
	w *window.Window,
) ([]top.Record, error) {
	return s.reader.Top(n, w)
}
