package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/time/window"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/snapshot"
)

func (s *Service) Snapshots(
	x context.Context,
	w *window.Window,
	limit int,
) ([]snapshot.Snapshot, error) {
	return s.store.Snapshots(x, w.Bound(s.clock(), constant.QuerySpan), limit)
}
