package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (s *Store) MustSaveUser(
	x context.Context,
	identifier int64,
	name string,
) {
	errors.Panic(s.SaveUser(x, identifier, name))
}
