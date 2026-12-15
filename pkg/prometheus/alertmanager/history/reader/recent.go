package reader

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/time/window"
)

func (r *Reader) Recent(w *window.Window) ([]record.Record, error) {
	return r.store.ByTimeRange(r.RecentWindow(w))
}
