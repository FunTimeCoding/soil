package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/client"
)

func (s *Store) CreateClient(x context.Context, c *client.Client) error {
	return s.database(x).Create(c).Error
}
