package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/status"
)

func (s *Service) Status(x context.Context) (*status.Status, error) {
	return s.reader.Status(x)
}
