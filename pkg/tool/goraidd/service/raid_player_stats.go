package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/store/record"
)

func (s *Service) RaidPlayerStats(x context.Context, raidIdentifier int) ([]record.RaidPlayer, error) {
	return s.store.RaidPlayerStats(x, raidIdentifier)
}
