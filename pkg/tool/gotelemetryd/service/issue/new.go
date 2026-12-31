package issue

import (
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/store"
	"time"
)

func New(
	s *store.Store,
	clock func() time.Time,
) *Service {
	return &Service{store: s, clock: clock}
}
