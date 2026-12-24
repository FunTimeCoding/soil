package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/feed"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
)

func (s *Service) AlertFeed(
	x context.Context,
	after uint,
	limit int,
) (*feed.Page[record.Record], error) {
	return s.reader.Feed(x, after, limit)
}
