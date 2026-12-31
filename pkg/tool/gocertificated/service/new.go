package service

import (
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/store"
	"time"
)

func New(
	s *store.Store,
	clock func() time.Time,
) *Service {
	return &Service{store: s, clock: clock}
}
