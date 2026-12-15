package reader

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store"
	"time"
)

func New(
	s *store.Store,
	clock func() time.Time,
) *Reader {
	return &Reader{store: s, clock: clock}
}
