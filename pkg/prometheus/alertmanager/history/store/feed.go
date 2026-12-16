package store

import (
	"github.com/funtimecoding/soil/pkg/feed"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
)

func (s *Store) Feed(
	after uint,
	limit int,
) (*feed.Page[record.Record], error) {
	var result []record.Record

	if e := s.database.
		Where("identifier > ?", after).
		Order("identifier").
		Limit(limit + 1).
		Find(&result).Error; e != nil {
		return nil, e
	}

	return feed.Cut(result, after, limit, record.Record.Cursor), nil
}
