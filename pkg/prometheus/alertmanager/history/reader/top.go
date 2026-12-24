package reader

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/top"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/time/window"
)

func (r *Reader) Top(
	x context.Context,
	n int,
	w *window.Window,
) ([]top.Record, error) {
	return r.store.Top(x, n, w.Bound(r.clock(), constant.HistoryTopSpan))
}
