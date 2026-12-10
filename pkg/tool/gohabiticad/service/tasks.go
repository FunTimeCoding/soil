package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/task"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Tasks(
	x context.Context,
	taskType string,
) ([]*task.Task, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*task.Task, error) {
			return s.client.Tasks(y, taskType)
		},
	)
}
