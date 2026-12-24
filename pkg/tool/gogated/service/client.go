package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/client"
)

func (s *Service) Client(x context.Context, identifier string) (*client.Client, error) {
	return s.store.ClientRow(x, identifier)
}
