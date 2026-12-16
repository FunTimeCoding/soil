package reader

import (
	"github.com/funtimecoding/soil/pkg/feed"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
)

func (r *Reader) Feed(
	after uint,
	limit int,
) (*feed.Page[record.Record], error) {
	return r.store.Feed(after, limit)
}
