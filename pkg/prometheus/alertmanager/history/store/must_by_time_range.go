package store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/time/window"
)

func (s *Store) MustByTimeRange(w *window.Window) []record.Record {
	result, e := s.ByTimeRange(w)
	errors.PanicOnError(e)

	return result
}
