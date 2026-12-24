package reader

import (
	"context"
	"github.com/funtimecoding/soil/pkg/feed"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
)

func (r *Reader) Feed(
	x context.Context,
	after uint,
	limit int,
) (*feed.Page[record.Record], error) {
	return r.store.Feed(x, after, limit)
}
