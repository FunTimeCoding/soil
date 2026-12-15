package store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/top"
	"github.com/funtimecoding/soil/pkg/time/window"
)

func (s *Store) MustTop(
	n int,
	w *window.Window,
) []top.Record {
	result, e := s.Top(n, w)
	errors.PanicOnError(e)

	return result
}
