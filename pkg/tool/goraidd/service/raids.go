package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/store/record"
)

func (s *Service) Raids(x context.Context) ([]record.Raid, error) {
	return s.store.Raids(x)
}
