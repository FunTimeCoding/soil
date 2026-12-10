package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/gear"
)

func (s *Service) Equip(
	x context.Context,
	key string,
) (*gear.Gear, error) {
	if e := s.guard.Attempt(
		context.WithoutCancel(x),
		func(y context.Context) error {
			return s.client.Equip(y, key)
		},
	); e != nil {
		return nil, e
	}

	return s.UserGear(x)
}
