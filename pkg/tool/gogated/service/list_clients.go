package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/client"
)

func (s *Service) ListClients(x context.Context) ([]*client.Client, error) {
	return s.store.ListClients(x)
}
