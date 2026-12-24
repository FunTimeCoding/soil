package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/client"
)

func (s *Store) ListClients(x context.Context) ([]*client.Client, error) {
	var result []*client.Client

	return result, s.database(x).Order("create_time desc").Find(&result).Error
}
