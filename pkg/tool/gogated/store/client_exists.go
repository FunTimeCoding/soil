package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gogated/model/client"
)

func (s *Store) ClientExists(
	x context.Context,
	identifier string,
) (bool, error) {
	var count int64
	e := s.database(x).
		Model(client.Stub()).
		Where("identifier = ?", identifier).
		Count(&count).Error

	return count > 0, e
}
