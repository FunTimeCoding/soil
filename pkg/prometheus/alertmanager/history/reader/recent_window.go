package reader

import (
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/time/window"
)

func (r *Reader) RecentWindow(w *window.Window) *window.Window {
	return w.Bound(r.clock(), constant.HistoryRecentSpan)
}
