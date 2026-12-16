package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/cron"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Cron(x context.Context) (*cron.Cron, error) {
	return peer.GuardedWrite(x, s.guard, s.client.Cron)
}
