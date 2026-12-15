package reader

import "github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"

func (r *Reader) Newer(
	identifier uint,
	limit int,
) ([]record.Record, error) {
	return r.store.Newer(identifier, limit)
}
