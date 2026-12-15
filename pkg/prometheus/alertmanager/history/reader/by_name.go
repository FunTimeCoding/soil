package reader

import "github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"

func (r *Reader) ByName(name string) ([]record.Record, error) {
	return r.store.Records(name)
}
