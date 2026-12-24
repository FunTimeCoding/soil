package reader

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/types/record_query"
)

func (r *Reader) Records(x context.Context, q *record_query.Query) ([]record.Record, error) {
	return r.store.Records(x, q)
}
