package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/result"
)

func (s *Service) ListContexts(x context.Context) ([]result.ContextEntry, error) {
	return s.store.ListContexts(x)
}
