package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/statistic"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) UserStats(x context.Context) (*statistic.Statistic, error) {
	return peer.Guarded(x, s.guard, s.client.UserStats)
}
