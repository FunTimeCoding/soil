package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (s *Store) MustDelete(
	x context.Context,
	callsign string,
	root string,
) int {
	result, e := s.Delete(x, callsign, root)
	errors.Panic(e)

	return result
}
