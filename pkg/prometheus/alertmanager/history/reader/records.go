package reader

import (
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/types/record_query"
)

func (r *Reader) Records(q *record_query.Query) ([]record.Record, error) {
	return r.store.Records(q)
}
