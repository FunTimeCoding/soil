package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/model/click"
)

func (s *Store) Create(x context.Context, label string) error {
	c := click.Stub()
	c.Label = label

	return s.mapper.WithContext(x).Create(c).Error
}
