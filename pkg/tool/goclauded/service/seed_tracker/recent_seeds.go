package seed_tracker

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/seed"
)

func (s *Service) RecentSeeds(x context.Context) ([]seed.Seed, error) {
	return s.store.RecentSeeds(x)
}
