package service

import (
	"github.com/funtimecoding/soil/pkg/feed"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
)

func (s *Service) AlertFeed(
	after uint,
	limit int,
) (*feed.Page[record.Record], error) {
	return s.reader.Feed(after, limit)
}
