package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"time"
)

func (s *Store) MustTouchRoot(
	x context.Context,
	root string,
	at time.Time,
) {
	errors.Panic(s.TouchRoot(x, root, at))
}
