package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/gear"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) UserGear(x context.Context) (*gear.Gear, error) {
	return peer.Guarded(x, s.guard, s.client.UserGear)
}
