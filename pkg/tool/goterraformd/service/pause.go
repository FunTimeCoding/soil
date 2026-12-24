package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/model/pause"
	"time"
)

func (s *Service) Pause(
	x context.Context,
	reason string,
	end *time.Time,
) (*pause.Pause, error) {
	return s.runner.Pause(x, reason, end)
}
