package reader

import "github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"

func (r *Reader) ByIdentifiers(identifiers []uint) ([]record.Record, error) {
	return r.store.ByIdentifiers(identifiers)
}
