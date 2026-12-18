package service

import (
	"github.com/funtimecoding/soil/pkg/provision/model/pause"
	"time"
)

func (s *Service) Pause(
	reason string,
	end *time.Time,
) (*pause.Pause, error) {
	return s.runner.Pause(reason, end)
}
