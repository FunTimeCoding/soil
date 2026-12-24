package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (s *Store) MustSaveChannel(
	x context.Context,
	identifier int64,
	name string,
) {
	errors.Panic(s.SaveChannel(x, identifier, name))
}
