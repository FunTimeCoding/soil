package reader

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/top"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/time/window"
)

func (r *Reader) Top(
	n int,
	w *window.Window,
) ([]top.Record, error) {
	return r.store.Top(n, w.Bound(r.clock(), constant.HistoryTopSpan))
}
