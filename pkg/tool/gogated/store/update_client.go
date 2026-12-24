package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/client"
)

func (s *Store) UpdateClient(x context.Context, row *client.Client) error {
	return s.database(x).Save(row).Error
}
