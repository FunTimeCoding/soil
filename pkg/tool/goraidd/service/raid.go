package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
)

func (s *Service) Raid(
	x context.Context,
	identifier uint,
) (*raid.Raid, error) {
	return s.store.Raid(x, identifier)
}
