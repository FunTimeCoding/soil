package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/statistic"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Allocate(
	x context.Context,
	stat string,
) (*statistic.Statistic, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*statistic.Statistic, error) {
			return s.client.Allocate(y, stat)
		},
	)
}
