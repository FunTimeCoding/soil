package reader

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/types/record_query"
	"github.com/funtimecoding/soil/pkg/time/window"
)

func (r *Reader) Recent(x context.Context, w *window.Window) ([]record.Record, error) {
	return r.store.Records(x, record_query.New().Window(r.RecentWindow(w)))
}
