package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/request"
	"github.com/funtimecoding/soil/pkg/habitica/task"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateTask(
	x context.Context,
	b *request.CreateTaskBody,
) (*task.Task, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*task.Task, error) {
			return s.client.CreateTask(y, b)
		},
	)
}
