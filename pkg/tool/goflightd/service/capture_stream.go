package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/event"
)

func (s *Service) CaptureStream(x context.Context) []error {
	e := s.logs.Follow(
		x,
		func(v *event.Event) error {
			return s.store.CreateEvent(context.WithoutCancel(x), *v)
		},
	)

	if e != nil {
		return []error{e}
	}

	return nil
}
