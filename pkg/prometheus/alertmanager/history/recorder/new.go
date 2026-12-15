package recorder

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store"
	"time"
)

func New(
	s *store.Store,
	retention time.Duration,
) *Recorder {
	return &Recorder{store: s, retention: retention}
}
