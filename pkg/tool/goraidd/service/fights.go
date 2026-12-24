package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/raid/model/fight"
)

func (s *Service) Fights(x context.Context) ([]fight.Fight, error) {
	return s.store.Fights(x)
}
