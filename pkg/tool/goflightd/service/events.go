package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/time/window"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/event"
)

func (s *Service) Events(
	x context.Context,
	w *window.Window,
	limit int,
) ([]event.Event, error) {
	return s.store.Events(x, w.Bound(s.clock(), constant.QuerySpan), limit)
}
