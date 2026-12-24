package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/store/result"
)

func (s *Service) Hosts(x context.Context) ([]*result.Host, error) {
	return s.store.Hosts(x)
}
