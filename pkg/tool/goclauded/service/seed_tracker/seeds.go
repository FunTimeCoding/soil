package seed_tracker

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/seed"
)

func (s *Service) Seeds(x context.Context) ([]seed.Seed, error) {
	return s.store.Seeds(x)
}
