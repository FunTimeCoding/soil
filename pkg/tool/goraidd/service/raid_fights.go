package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/raid/model/fight"
)

func (s *Service) RaidFights(x context.Context, raidIdentifier int) ([]fight.Fight, error) {
	return s.store.RaidFights(x, raidIdentifier)
}
